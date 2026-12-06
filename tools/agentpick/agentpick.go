// Package agentpick decides which GitHub issues the triage and fixer agents may work on: who is trusted, which issues
// qualify, what each costs in points and which fit a run's budget. The agents' prompts call it through `ci agent`
// instead of applying these rules by reading them, so the rules are code with tests, not text a model might misread.
package agentpick

import (
	"context"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
)

// Labels and markers the agents use (see .github/agents/).
const (
	LabelHold       = "hold"
	LabelSkip       = "agent-skip"
	LabelActionable = "triage:actionable"
	LabelNeedsInfo  = "triage:needs-info"
	LabelPriority   = "priority"

	prefixTriage = "triage:"
	prefixEffort = "effort:"

	// MarkerAgent ends every comment the triage agent posts; MarkerFixer every comment the fixer posts on an issue.
	MarkerAgent = "<!-- issue-agent -->"
	MarkerFixer = "<!-- issue-fixer -->"

	maxTriageComments = 3 // a needs-info issue is not triaged again after this many triage comments
	maxPoints         = 8 // above this an issue needs a human
	defaultPoints     = 3
	sizeSmall         = 2
	sizeMedium        = 5
)

// Issue is what the API gives for an open issue (pull requests excluded), without its body or comments.
type Issue struct {
	Number       int
	Title        string
	Author       string
	Association  string
	Labels       []string
	Created      time.Time
	CommentCount int
}

// Comment is one comment on an issue.
type Comment struct {
	Association string
	Body        string
}

// PR is an open pull request.
type PR struct {
	Number int
	Head   string
	Body   string
}

// Source is where the rules read from: the GitHub API in production, a fake in the tests. Comments is only called for
// issues whose author is trusted, so the text of anyone else's issue is never read.
type Source interface {
	Issues(ctx context.Context) ([]Issue, error)
	Comments(ctx context.Context, number int) ([]Comment, error)
	Branches(ctx context.Context) ([]string, error)
	OpenPRs(ctx context.Context) ([]PR, error)
	// RecentBranches counts the claude/issue-*-login branches pushed since the given time.
	RecentBranches(ctx context.Context, login string, since time.Time) (int, error)
}

// Trusted reports whether an author_association is the owner, a member or a collaborator. It is the only way trust is
// decided: it is read from the API and cannot be edited by anyone who is not already trusted.
func Trusted(association string) bool {
	return association == "OWNER" || association == "MEMBER" || association == "COLLABORATOR"
}

func (i Issue) has(label string) bool { return slices.Contains(i.Labels, label) }

func (i Issue) hasPrefix(prefix string) bool {
	return slices.ContainsFunc(i.Labels, func(l string) bool { return strings.HasPrefix(l, prefix) })
}

func (i Issue) skipped() bool { return i.has(LabelHold) || i.has(LabelSkip) }

// older orders issues oldest first, ties by number.
func older(a, b Issue) int {
	if c := a.Created.Compare(b.Created); c != 0 {
		return c
	}
	return a.Number - b.Number
}

// lastMarker is the index of the last comment that carries either agent marker, or -1.
func lastMarker(comments []Comment) int {
	for i, c := range slices.Backward(comments) {
		if hasMarker(c.Body) {
			return i
		}
	}
	return -1
}

func hasMarker(body string) bool {
	return strings.Contains(body, MarkerAgent) || strings.Contains(body, MarkerFixer)
}

var (
	branchRe = regexp.MustCompile(`^(?:claude|agent)/issue-(\d+)-`)
	closesRe = regexp.MustCompile(`(?i)\b(?:fix|fixes|fixed|close|closes|closed|resolve|resolves|resolved):? +#(\d+)`)
	pointsRe = regexp.MustCompile(`<!-- points:(\d+) -->`)
	sizeRe   = regexp.MustCompile("size: `(small|medium|large)`")
)

// branchIssues are the issue numbers that existing branches (claude/issue-N-*, agent/issue-N-*) are working on.
func branchIssues(branches []string) map[int]bool {
	out := map[int]bool{}
	for _, b := range branches {
		if m := branchRe.FindStringSubmatch(b); m != nil {
			n, _ := strconv.Atoi(m[1])
			out[n] = true
		}
	}
	return out
}

// prIssues are the issue numbers that open pull requests are for: by branch name or by "Fixes #N" in the body.
func prIssues(prs []PR) map[int]bool {
	out := map[int]bool{}
	for _, p := range prs {
		for n := range branchIssues([]string{p.Head}) {
			out[n] = true
		}
		for _, m := range closesRe.FindAllStringSubmatch(p.Body, -1) {
			n, _ := strconv.Atoi(m[1])
			out[n] = true
		}
	}
	return out
}
