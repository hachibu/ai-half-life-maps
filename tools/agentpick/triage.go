package agentpick

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Kind says why an issue is on the triage list.
type Kind string

// The three reasons the triage agent looks at an issue.
const (
	KindNew      Kind = "NEW"      // never triaged: needs a verdict, labels and a comment
	KindReplied  Kind = "REPLIED"  // triage:needs-info and a trusted person has written since: triage it again
	KindUnscored Kind = "UNSCORED" // triaged but has no effort label: add the label only
)

// TriagePick is one issue the triage agent should handle.
type TriagePick struct {
	Number int    `json:"number"`
	Kind   Kind   `json:"kind"`
	Title  string `json:"title"`
	Author string `json:"author"`
}

// Triage lists up to max issues for the triage agent, oldest first: trusted authors only, never hold or agent-skip.
func Triage(ctx context.Context, src Source, limit int) ([]TriagePick, error) {
	issues, err := src.Issues(ctx)
	if err != nil {
		return nil, fmt.Errorf("listing issues: %w", err)
	}
	slices.SortFunc(issues, older)
	picks := []TriagePick{}
	for _, is := range issues {
		if len(picks) >= limit {
			break
		}
		if !Trusted(is.Association) || is.skipped() {
			continue
		}
		kind, err := triageKind(ctx, src, is)
		if err != nil {
			return nil, err
		}
		if kind != "" {
			picks = append(picks, TriagePick{Number: is.Number, Kind: kind, Title: is.Title, Author: is.Author})
		}
	}
	return picks, nil
}

// triageKind classifies one trusted issue, or returns "" when there is nothing to do.
func triageKind(ctx context.Context, src Source, is Issue) (Kind, error) {
	switch {
	case !is.hasPrefix(prefixTriage):
		// New, unless a triage comment exists already. Comments are only read when there are some.
		if is.CommentCount > 0 {
			comments, err := src.Comments(ctx, is.Number)
			if err != nil {
				return "", fmt.Errorf("reading comments of #%d: %w", is.Number, err)
			}
			if slices.ContainsFunc(comments, func(c Comment) bool { return strings.Contains(c.Body, MarkerAgent) }) {
				return "", nil
			}
		}
		return KindNew, nil
	case is.has(LabelNeedsInfo):
		comments, err := src.Comments(ctx, is.Number)
		if err != nil {
			return "", fmt.Errorf("reading comments of #%d: %w", is.Number, err)
		}
		if replied(comments) {
			return KindReplied, nil
		}
	}
	if (is.has(LabelActionable) || is.has(LabelNeedsInfo)) && !is.hasPrefix(prefixEffort) {
		return KindUnscored, nil
	}
	return "", nil
}

// replied: after the last triage or fixer comment, a trusted person wrote something that is not an agent comment.
// Three triage comments are the limit, so an issue never loops.
func replied(comments []Comment) bool {
	agent := 0
	for _, c := range comments {
		if strings.Contains(c.Body, MarkerAgent) {
			agent++
		}
	}
	last := lastMarker(comments)
	if last < 0 || agent >= maxTriageComments {
		return false
	}
	return slices.ContainsFunc(comments[last+1:], func(c Comment) bool { return Trusted(c.Association) && !hasMarker(c.Body) })
}
