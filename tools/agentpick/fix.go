package agentpick

import (
	"context"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"
)

// FixOptions are the limits of one fixer run.
type FixOptions struct {
	Max       int       // issues per run
	Budget    int       // points per run
	PerAuthor int       // fixes per issue author, counting branches pushed in the last 24 hours
	Front     []int     // issues the agent wants first (it judged that they shrink geometry on a nearly full map)
	Now       time.Time // the clock, for the 24 hours
}

// Chosen is an issue the fixer should work on.
type Chosen struct {
	Number int    `json:"number"`
	Title  string `json:"title"`
	Author string `json:"author"`
	Points int    `json:"points"`
}

// Skipped says why an issue is not on the list.
type Skipped struct {
	Number int    `json:"number"`
	Reason string `json:"reason"`
}

// FixPlan is the fixer's work list, in the order to do it (cheapest first), with the reasons for everything else.
type FixPlan struct {
	Selected   []Chosen  `json:"selected"`
	Skipped    []Skipped `json:"skipped"`
	BudgetLeft int       `json:"budget_left"`
}

type candidate struct {
	Chosen
	created  time.Time
	priority bool
	front    int // position in FixOptions.Front, or -1
}

// Fix picks the issues for one fixer run: qualifying issues, over-8-point ones dropped, ordered (requested first, then
// priority, then oldest), walked against the point budget and the per-author limit.
func Fix(ctx context.Context, src Source, opt FixOptions) (FixPlan, error) {
	issues, err := src.Issues(ctx)
	if err != nil {
		return FixPlan{}, fmt.Errorf("listing issues: %w", err)
	}
	branches, err := src.Branches(ctx)
	if err != nil {
		return FixPlan{}, fmt.Errorf("listing branches: %w", err)
	}
	prs, err := src.OpenPRs(ctx)
	if err != nil {
		return FixPlan{}, fmt.Errorf("listing pull requests: %w", err)
	}
	taken := branchIssues(branches)
	for n := range prIssues(prs) {
		taken[n] = true
	}
	plan := FixPlan{Selected: []Chosen{}, Skipped: []Skipped{}}
	var cands []candidate
	for _, is := range issues {
		c, reason, err := qualify(ctx, src, is, taken[is.Number])
		if err != nil {
			return FixPlan{}, err
		}
		if reason != "" {
			plan.Skipped = append(plan.Skipped, Skipped{Number: is.Number, Reason: reason})
			continue
		}
		c.front = slices.Index(opt.Front, is.Number)
		cands = append(cands, c)
	}
	sortCandidates(cands)
	if err := walk(ctx, src, cands, opt, &plan); err != nil {
		return FixPlan{}, err
	}
	// Do the cheapest first, oldest among equals.
	slices.SortStableFunc(plan.Selected, func(a, b Chosen) int { return a.Points - b.Points })
	return plan, nil
}

// qualify applies the trust and state rules to one issue. A non-empty reason means it does not qualify. Comments are
// only read for trusted issues that pass every cheaper test.
func qualify(ctx context.Context, src Source, is Issue, taken bool) (candidate, string, error) {
	switch {
	case !Trusted(is.Association):
		return candidate{}, "author is not the owner, a member or a collaborator", nil
	case !is.has(LabelActionable):
		return candidate{}, "not labelled " + LabelActionable, nil
	case is.skipped():
		return candidate{}, "labelled hold or agent-skip", nil
	case taken:
		return candidate{}, "a branch or an open pull request exists", nil
	}
	comments, err := src.Comments(ctx, is.Number)
	if err != nil {
		return candidate{}, "", fmt.Errorf("reading comments of #%d: %w", is.Number, err)
	}
	if last := lastMarker(comments); last >= 0 && strings.Contains(comments[last].Body, MarkerFixer) {
		return candidate{}, "the fixer gave up and nobody has triaged it again", nil
	}
	pts := points(is, comments)
	if pts > maxPoints {
		return candidate{}, fmt.Sprintf("%d points: needs a human", pts), nil
	}
	return candidate{
		Chosen:   Chosen{Number: is.Number, Title: is.Title, Author: is.Author, Points: pts},
		created:  is.Created,
		priority: is.has(LabelPriority),
	}, "", nil
}

// points is the effort estimate: the effort:N label, else the last <!-- points:N --> in a trusted triage comment,
// else the size in the triage line (small 2, medium 5), else 3.
func points(is Issue, comments []Comment) int {
	for _, l := range is.Labels {
		if n, ok := strings.CutPrefix(l, prefixEffort); ok {
			if v, err := strconv.Atoi(n); err == nil {
				return v
			}
		}
	}
	for _, c := range slices.Backward(comments) {
		if !Trusted(c.Association) || !strings.Contains(c.Body, MarkerAgent) {
			continue
		}
		if m := pointsRe.FindStringSubmatch(c.Body); m != nil {
			v, _ := strconv.Atoi(m[1])
			return v
		}
		if m := sizeRe.FindStringSubmatch(c.Body); m != nil {
			switch m[1] {
			case "small":
				return sizeSmall
			case "medium":
				return sizeMedium
			}
			return maxPoints // large: the most an agent may take
		}
	}
	return defaultPoints
}

// sortCandidates: requested first, then priority, then oldest.
func sortCandidates(c []candidate) {
	rank := func(x candidate) int {
		switch {
		case x.front >= 0:
			return x.front
		case x.priority:
			return 1 << 20
		}
		return 1 << 21
	}
	slices.SortStableFunc(c, func(a, b candidate) int {
		if d := rank(a) - rank(b); d != 0 {
			return d
		}
		if d := a.created.Compare(b.created); d != 0 {
			return d
		}
		return a.Number - b.Number
	})
}

// walk takes candidates from the top while they fit the budget and the per-author limit, up to Max.
func walk(ctx context.Context, src Source, cands []candidate, opt FixOptions, plan *FixPlan) error {
	left := opt.Budget
	byAuthor := map[string]int{}
	recent := map[string]int{}
	for _, c := range cands {
		if len(plan.Selected) >= opt.Max || left <= 0 {
			plan.Skipped = append(plan.Skipped, Skipped{Number: c.Number, Reason: "run limit reached"})
			continue
		}
		if c.Points > left {
			plan.Skipped = append(plan.Skipped, Skipped{Number: c.Number, Reason: fmt.Sprintf("%d points do not fit the %d left", c.Points, left)})
			continue
		}
		if _, ok := recent[c.Author]; !ok {
			n, err := src.RecentBranches(ctx, c.Author, opt.Now.Add(-24*time.Hour))
			if err != nil {
				return fmt.Errorf("counting recent branches of %s: %w", c.Author, err)
			}
			recent[c.Author] = n
		}
		if recent[c.Author]+byAuthor[c.Author] >= opt.PerAuthor {
			plan.Skipped = append(plan.Skipped, Skipped{Number: c.Number, Reason: "author limit reached"})
			continue
		}
		byAuthor[c.Author]++
		left -= c.Points
		plan.Selected = append(plan.Selected, c.Chosen)
	}
	plan.BudgetLeft = left
	return nil
}
