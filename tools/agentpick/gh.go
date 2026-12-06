package agentpick

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"strings"
	"time"
)

const jqEach = ".[]"

// GH reads from the GitHub API through the gh command line tool, which already holds the credentials.
type GH struct {
	Repo string // owner/name
}

// fetchAll runs `gh api --paginate PATH --jq JQ` and decodes every JSON value it prints: one per item of a list
// (jq ".[]"), or the one object of a single resource (jq ".").
func fetchAll[T any](ctx context.Context, path, jq string) ([]T, error) {
	cmd := exec.CommandContext(ctx, "gh", "api", "--paginate", path, "--jq", jq) //nolint:gosec // a fixed command; the path is built from the repository name and numbers
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("gh api %s: %w: %s", path, err, strings.TrimSpace(stderr.String()))
	}
	var items []T
	dec := json.NewDecoder(bytes.NewReader(out))
	for {
		var v T
		if err := dec.Decode(&v); errors.Is(err, io.EOF) {
			return items, nil
		} else if err != nil {
			return nil, fmt.Errorf("decoding gh api %s: %w", path, err)
		}
		items = append(items, v)
	}
}

type apiIssue struct {
	Number      int                     `json:"number"`
	Title       string                  `json:"title"`
	User        struct{ Login string }  `json:"user"`
	Association string                  `json:"author_association"`
	Labels      []struct{ Name string } `json:"labels"`
	Created     time.Time               `json:"created_at"`
	Comments    int                     `json:"comments"`
	PullRequest *struct{}               `json:"pull_request"`
}

// Issues lists open issues, pull requests excluded.
func (g GH) Issues(ctx context.Context) ([]Issue, error) {
	raw, err := fetchAll[apiIssue](ctx, "repos/"+g.Repo+"/issues?state=open&per_page=100", jqEach)
	if err != nil {
		return nil, err
	}
	var out []Issue
	for _, r := range raw {
		if r.PullRequest != nil {
			continue
		}
		is := Issue{Number: r.Number, Title: r.Title, Author: r.User.Login, Association: r.Association, Created: r.Created, CommentCount: r.Comments}
		for _, l := range r.Labels {
			is.Labels = append(is.Labels, l.Name)
		}
		out = append(out, is)
	}
	return out, nil
}

// Comments lists the comments of one issue.
func (g GH) Comments(ctx context.Context, number int) ([]Comment, error) {
	raw, err := fetchAll[struct {
		Association string `json:"author_association"`
		Body        string `json:"body"`
	}](ctx, fmt.Sprintf("repos/%s/issues/%d/comments?per_page=100", g.Repo, number), jqEach)
	if err != nil {
		return nil, err
	}
	out := make([]Comment, len(raw))
	for i, r := range raw {
		out[i] = Comment{Association: r.Association, Body: r.Body}
	}
	return out, nil
}

type apiRef struct {
	Ref    string               `json:"ref"`
	Object struct{ SHA string } `json:"object"`
}

func (g GH) refs(ctx context.Context) ([]apiRef, error) {
	var all []apiRef
	for _, prefix := range []string{"claude/issue-", "agent/issue-"} {
		r, err := fetchAll[apiRef](ctx, "repos/"+g.Repo+"/git/matching-refs/heads/"+prefix, jqEach)
		if err != nil {
			return nil, err
		}
		all = append(all, r...)
	}
	return all, nil
}

// Branches lists the claude/issue-* and agent/issue-* branches.
func (g GH) Branches(ctx context.Context) ([]string, error) {
	refs, err := g.refs(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]string, len(refs))
	for i, r := range refs {
		out[i] = strings.TrimPrefix(r.Ref, "refs/heads/")
	}
	return out, nil
}

// OpenPRs lists open pull requests.
func (g GH) OpenPRs(ctx context.Context) ([]PR, error) {
	raw, err := fetchAll[struct {
		Number int                  `json:"number"`
		Head   struct{ Ref string } `json:"head"`
		Body   string               `json:"body"`
	}](ctx, "repos/"+g.Repo+"/pulls?state=open&per_page=100", jqEach)
	if err != nil {
		return nil, err
	}
	out := make([]PR, len(raw))
	for i, r := range raw {
		out[i] = PR{Number: r.Number, Head: r.Head.Ref, Body: r.Body}
	}
	return out, nil
}

// RecentBranches counts claude/issue-*-login branches whose newest commit is newer than since.
func (g GH) RecentBranches(ctx context.Context, login string, since time.Time) (int, error) {
	refs, err := g.refs(ctx)
	if err != nil {
		return 0, err
	}
	n := 0
	for _, r := range refs {
		if !strings.HasSuffix(r.Ref, "-"+login) || !strings.Contains(r.Ref, "/claude/issue-") {
			continue
		}
		commits, err := fetchAll[struct {
			Commit struct {
				Committer struct{ Date time.Time } `json:"committer"`
			} `json:"commit"`
		}](ctx, "repos/"+g.Repo+"/commits/"+r.Object.SHA, ".")
		if err != nil {
			return 0, err
		}
		if len(commits) == 1 && commits[0].Commit.Committer.Date.After(since) {
			n++
		}
	}
	return n, nil
}
