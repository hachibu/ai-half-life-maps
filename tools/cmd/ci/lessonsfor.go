package main

import (
	"fmt"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"
)

const (
	areaWorkflow = "workflow"
	dirMaps      = "maps"
	flagCheck    = "--check"
)

// areasFor guesses which lesson areas matter for the files about to be changed.
func areasFor(files []string) (areas map[string]bool, mapNames map[string]bool) {
	areas, mapNames = map[string]bool{areaWorkflow: true}, map[string]bool{}
	for _, f := range files {
		f = filepath.ToSlash(f)
		parts := strings.Split(f, "/")
		low := strings.ToLower(f)
		if len(parts) > 1 && parts[0] == dirMaps {
			mapNames[parts[1]] = true
		}
		switch {
		case strings.Contains(low, "textur") || strings.Contains(low, "tex.go") || strings.Contains(low, "names.go"):
			areas["textures"] = true
		case strings.Contains(low, "light") || strings.Contains(low, "rad"):
			areas["lighting"] = true
		case strings.HasPrefix(f, ".github") || f == "Makefile" || strings.Contains(low, "/ci/"):
			areas["ci"], areas["github"] = true, true
		case strings.HasPrefix(f, "tools/"):
			areas["go"] = true
		}
		if strings.HasSuffix(f, ".go") {
			areas["go"] = true
		}
	}
	return areas, mapNames
}

// cmdLessonsFor prints the lessons that apply to the files about to be changed: the workflow ones always, the
// others by area, and a map's own lessons (those tagged with it). The full list stays in AGENTS.md.
func cmdLessonsFor(root string, files []string) (int, error) {
	maps := map[string]bool{}
	for _, d := range subdirs(filepath.Join(root, dirMaps)) {
		maps[filepath.Base(d)] = true
	}
	paths, err := filepath.Glob(filepath.Join(root, "docs", "lessons", "*.md"))
	if err != nil {
		return 1, err
	}
	slices.Sort(paths)
	areas, mapNames := areasFor(files)
	words := fileWords(files)
	type scored struct {
		line  string
		score int
	}
	var out []scored
	for _, p := range paths {
		if filepath.Base(p) == "README.md" {
			continue
		}
		l, _ := parseLesson(p, maps)
		score := 0
		for _, t := range l.tags {
			if mapNames[strings.TrimSpace(t)] {
				score++
			}
		}
		if areas[l.area] {
			score++
		}
		for _, lw := range regexp.MustCompile(`[a-z]{4,}`).FindAllString(strings.ToLower(l.file+" "+l.title), -1) {
			lw = strings.TrimSuffix(lw, "s")
			for w := range words {
				if strings.Contains(w, lw) || strings.Contains(lw, w) {
					score += 3
					break
				}
			}
		}
		if score >= 3 || l.area == areaWorkflow {
			out = append(out, scored{fmt.Sprintf("docs/lessons/%s  [%s]  %s", l.file, l.area, l.title), score})
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].score > out[j].score })
	for _, o := range out[:min(len(out), 12)] {
		fmt.Println(o.line)
	}
	fmt.Printf("%d lessons shown for %s (best match first; the full list is in AGENTS.md)\n", min(len(out), 12), strings.Join(files, " "))
	return 0, nil
}

// fileWords are the words in the files' names (prop, model, video, reel, ...), the way a lesson's name might use them.
func fileWords(files []string) map[string]bool {
	skip := map[string]bool{dirMaps: true, "tools": true, "main": true, "go": true, "justincon": true, "layout": true, "cmd": true}
	w := map[string]bool{}
	for _, f := range files {
		for _, t := range regexp.MustCompile(`[a-z]{4,}`).FindAllString(strings.ToLower(f), -1) {
			t = strings.TrimSuffix(t, "s")
			if !skip[t] {
				w[t] = true
			}
		}
	}
	return w
}
