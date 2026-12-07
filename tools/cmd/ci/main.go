// ci: the CI helpers, in one command (run from the repo root; `make tools` builds build/bin/ci).
//
//	ci package MAP                                  build/MAP/valve + .res + README -> build/MAP/MAP.zip
//	ci previews store ARTIFACTS WORKTREE PREFIX     PNG previews -> WORKTREE/PREFIX/<map>/*.jpg
//	ci previews comment WORKTREE PREFIX REPO REF RUN_URL    the PR's before/after markdown, to stdout
//	ci previews gate WORKTREE PREFIX "map1 map2"    visual gate: exit 1 with reasons
//	ci videocheck FILE...                           a walkthrough is a whole 30 to 40 s, one video + one audio stream, Discord size, not dark
//	ci compare BEFORE_DIR AFTER_DIR OUT.png [VIEW...]   side-by-side before/after sheet (default: the 6 most changed views)
//	ci lessons --for FILE...                        only the lessons that apply to the files you will change
//	ci codemap [--check]                            docs/CODEMAP.md: one line per package and file, from the doc comments
//	ci new feature MAP NAME                         a new maps/MAP/NAME.go feature file to fill in (maps with feature.go)
//	ci lessons [--check]                            check docs/lessons/*.md and write their index into AGENTS.md
//	ci readme [--check] [--version V]               regenerate (or check) the READMEs' screenshot sections
//	ci agent triage|fix [flags]                     the issues an agent may work on, as JSON (rules: tools/agentpick)
package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

var (
	errUsage      = errors.New("usage: see the comment at the top of tools/cmd/ci/main.go")
	errNoRepoRoot = errors.New("not inside the repository (no go.mod above the current directory)")
)

func main() {
	code, err := run(os.Args[1:])
	if err != nil {
		fmt.Fprintln(os.Stderr, "ci:", err)
		if code == 0 {
			code = 1
		}
	}
	os.Exit(code)
}

func run(args []string) (int, error) {
	if len(args) == 0 {
		return 2, errUsage
	}
	root, err := repoRoot()
	if err != nil {
		return 1, err
	}
	switch {
	case args[0] == "package" && len(args) == 2:
		return 0, cmdPackage(root, args[1])
	case args[0] == "previews" && len(args) >= 2:
		return cmdPreviews(args[1:])
	case args[0] == "videocheck" && len(args) >= 2:
		return 0, cmdVideoCheck(args[1:])
	case args[0] == "compare" && len(args) >= 4:
		return 0, cmdCompare(args[1], args[2], args[3], args[4:])
	case args[0] == "lessons" && len(args) > 2 && args[1] == "--for":
		return cmdLessonsFor(root, args[2:])
	case args[0] == "codemap":
		return cmdCodemap(root, len(args) > 1 && args[1] == flagCheck)
	case args[0] == "new" && len(args) == 4 && args[1] == "feature":
		return 0, cmdNewFeature(root, args[2], args[3])
	case args[0] == "lessons":
		return cmdLessons(root, len(args) > 1 && args[1] == flagCheck)
	case args[0] == "readme":
		return readmeArgs(root, args[1:])
	case args[0] == "agent":
		return cmdAgent(args[1:])
	}
	return 2, errUsage
}

// repoRoot is the nearest directory at or above the working directory that holds go.mod.
func repoRoot() (string, error) {
	d, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		if _, err := os.Stat(filepath.Join(d, "go.mod")); err == nil {
			return d, nil
		}
		up := filepath.Dir(d)
		if up == d {
			return "", errNoRepoRoot
		}
		d = up
	}
}

// readmeArgs parses `ci readme [--check] [--version V]`.
func readmeArgs(root string, args []string) (int, error) {
	check, version := false, ""
	for i := 0; i < len(args); i++ {
		switch {
		case args[i] == flagCheck:
			check = true
		case args[i] == "--version" && i+1 < len(args):
			version = args[i+1]
			i++
		default:
			return 2, errUsage
		}
	}
	return cmdReadme(root, check, version)
}
