package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"

	"halflifemaps/tools/agentpick"
)

var errAgentUsage = errors.New("usage: ci agent triage [--max N] | ci agent fix [--max N] [--budget N] [--per-author N] [--front N,N]")

// cmdAgent prints the work list of an issue agent as JSON: which issues it may touch and why the rest are left out.
// The rules are in tools/agentpick; the agents' prompts (.github/agents/) call this instead of applying them by hand.
func cmdAgent(args []string) (int, error) {
	if len(args) == 0 {
		return 2, errAgentUsage
	}
	fs := flag.NewFlagSet("agent "+args[0], flag.ContinueOnError)
	repo := fs.String("repo", "", "owner/name (default: $GITHUB_REPOSITORY, else the gh repository)")
	limit := fs.Int("max", 0, "most issues in the list (default 50 for triage, 5 for fix)")
	budget := fs.Int("budget", 20, "fix: effort points per run")
	perAuthor := fs.Int("per-author", 5, "fix: most fixes per issue author per run and per 24 hours")
	front := fs.String("front", "", "fix: comma-separated issue numbers to put first")
	if err := fs.Parse(args[1:]); err != nil {
		return 2, errAgentUsage
	}
	ctx := context.Background()
	name, err := repoName(ctx, *repo)
	if err != nil {
		return 1, err
	}
	src := agentpick.GH{Repo: name}
	switch args[0] {
	case "triage":
		return printJSON(agentpick.Triage(ctx, src, orDefault(*limit, 50)))
	case "fix":
		nums, err := parseNumbers(*front)
		if err != nil {
			return 2, err
		}
		return printJSON(agentpick.Fix(ctx, src, agentpick.FixOptions{
			Max: orDefault(*limit, 5), Budget: *budget, PerAuthor: *perAuthor, Front: nums, Now: time.Now(),
		}))
	}
	return 2, errAgentUsage
}

func orDefault(v, d int) int {
	if v > 0 {
		return v
	}
	return d
}

func printJSON(v any, err error) (int, error) {
	if err != nil {
		return 1, err
	}
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	return 0, enc.Encode(v)
}

func parseNumbers(s string) ([]int, error) {
	var out []int
	for f := range strings.SplitSeq(s, ",") {
		if f = strings.TrimSpace(f); f == "" {
			continue
		}
		n, err := strconv.Atoi(strings.TrimPrefix(f, "#"))
		if err != nil {
			return nil, fmt.Errorf("--front: %q is not an issue number: %w", f, err)
		}
		out = append(out, n)
	}
	return out, nil
}

func repoName(ctx context.Context, flagValue string) (string, error) {
	if flagValue != "" {
		return flagValue, nil
	}
	if env := os.Getenv("GITHUB_REPOSITORY"); env != "" {
		return env, nil
	}
	out, err := exec.CommandContext(ctx, "gh", "repo", "view", "--json", "nameWithOwner", "--jq", ".nameWithOwner").Output()
	if err != nil {
		return "", fmt.Errorf("finding the repository (pass --repo owner/name): %w", err)
	}
	return strings.TrimSpace(string(out)), nil
}
