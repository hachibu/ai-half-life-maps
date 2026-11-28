package main

// The screenshot sections of the READMEs, generated so no one hand-maintains a list of maps.
//
// Main README: the block between <!-- maps:start --> and <!-- maps:end --> gets a featured screenshot and a
// table of every map (from maps/*/map.toml: title, description, `hero` view, `featured = true` with an optional `banner` view for the top shot, and `gallery`,
// a comma-separated list of extra views to show small; default the first three after the hero), with links to
// its walkthrough video (maps with a video/ program) and its playable zip in the latest release.
// Map READMEs: the block between <!-- screenshots:start --> and <!-- screenshots:end --> (appended if missing)
// gets every view the map program lists (`go run ./maps/<map> views`). Images are the screenshots CI renders for main on every release (the
// `previews` branch, main/<map>/<view>.jpg), so they stay current without committing images. Their URLs carry a
// version (`?v=<previews commit>`) so browsers fetch new images after `make readme V=<commit>`; without V the
// version already in README.md is kept.

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

var (
	errNoMarkers = errors.New("README has no generated-block markers")
	errNoView    = errors.New("map.toml names a view the map doesn't have")
)

var reImgVersion = regexp.MustCompile(`/previews/main/[^"?]+\.jpg\?v=([\w.-]+)`)

type mapMeta struct {
	dir, title, description, hero string
	banner                        string
	featured, video               bool
	views, gallery                []string
}

// galleryViews is map.toml's gallery list, or by default the first three views other than the hero.
func galleryViews(list, hero string, views []string) []string {
	var out []string
	if list != "" {
		for v := range strings.SplitSeq(list, ",") {
			out = append(out, strings.TrimSpace(v))
		}
		return out
	}
	for _, v := range views {
		if v != hero && len(out) < 3 {
			out = append(out, v)
		}
	}
	return out
}

// readToml reads the flat `key = "string"` / `key = true` lines map.toml uses.
func readToml(path string) (map[string]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close() //nolint:errcheck // read-only
	kv := map[string]string{}
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		k, v, ok := strings.Cut(line, "=")
		if !ok || strings.HasPrefix(line, "#") {
			continue
		}
		v = strings.TrimSpace(v)
		if s, err := strconv.Unquote(v); err == nil {
			v = s
		}
		kv[strings.TrimSpace(k)] = v
	}
	return kv, sc.Err()
}

// mapViewNames asks the map's own program (go run ./maps/<map> views) for its view names, in order.
func mapViewNames(root, name string) ([]string, error) {
	cmd := exec.CommandContext(context.Background(), "go", "run", "./maps/"+name, "views") //nolint:gosec // a map directory from maps/
	cmd.Dir = root
	cmd.Stderr = os.Stderr
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("views of %s: %w", name, err)
	}
	var vs []json.RawMessage
	if err := json.Unmarshal(out, &vs); err != nil {
		return nil, err
	}
	names := make([]string, 0, len(vs))
	for _, v := range vs {
		var row []json.RawMessage
		var n string
		if err := json.Unmarshal(v, &row); err != nil || len(row) == 0 || json.Unmarshal(row[0], &n) != nil {
			return nil, fmt.Errorf("views of %s: bad entry %s", name, v) //nolint:err113 // names the entry
		}
		names = append(names, n)
	}
	return names, nil
}

func loadMaps(root string) ([]mapMeta, error) {
	var out []mapMeta
	for _, d := range subdirs(filepath.Join(root, "maps")) {
		name := filepath.Base(d)
		toml := filepath.Join(d, "map.toml")
		if strings.HasPrefix(name, "_") || !exists(toml) {
			continue
		}
		kv, err := readToml(toml)
		if err != nil {
			return nil, err
		}
		vs, err := mapViewNames(root, name)
		if err != nil {
			return nil, err
		}
		m := mapMeta{
			dir: name, title: kv["title"], description: kv["description"], hero: kv["hero"],
			featured: kv["featured"] == "true", views: vs,
		}
		if m.hero == "" && len(vs) > 0 {
			m.hero = vs[0]
		}
		m.gallery = galleryViews(kv["gallery"], m.hero, vs)
		m.video = exists(filepath.Join(d, "video"))
		m.banner = kv["banner"]
		if m.banner == "" {
			m.banner = m.hero
		}
		for _, v := range append([]string{m.hero, m.banner}, m.gallery...) {
			if !slices.Contains(vs, v) {
				return nil, fmt.Errorf("%w: %s in maps/%s/map.toml", errNoView, v, name)
			}
		}
		out = append(out, m)
	}
	return out, nil
}

func ghRepo(root string) string {
	if r := os.Getenv("GITHUB_REPOSITORY"); r != "" {
		return r
	}
	cmd := exec.CommandContext(context.Background(), "git", "remote", "get-url", "origin")
	cmd.Dir = root
	b, _ := cmd.Output()
	u := strings.TrimSuffix(strings.TrimRight(strings.TrimSpace(string(b)), "/"), ".git")
	if i := strings.LastIndex(u, "github.com"); i >= 0 {
		u = u[i+len("github.com"):]
	}
	return strings.TrimLeft(u, ":/")
}

func replaceBlock(text, tag, body string, appendIfMissing bool) (string, error) {
	start, end := "<!-- "+tag+":start -->", "<!-- "+tag+":end -->"
	block := start + "\n<!-- generated by `make readme`: don't edit by hand -->\n" + strings.TrimSpace(body) + "\n" + end
	if strings.Contains(text, start) && strings.Contains(text, end) {
		re := regexp.MustCompile(`(?s)` + regexp.QuoteMeta(start) + `.*?` + regexp.QuoteMeta(end))
		return re.ReplaceAllLiteralString(text, block), nil
	}
	if appendIfMissing {
		return strings.TrimRight(text, " \t\r\n\f\v") + "\n\n" + block + "\n", nil
	}
	return "", fmt.Errorf("%w: %s ... %s", errNoMarkers, start, end)
}

// imgURL is a screenshot on the previews branch, with the cache-busting version when there is one.
func imgURL(repo, dir, view, version string) string {
	u := fmt.Sprintf("https://raw.githubusercontent.com/%s/previews/main/%s/%s.jpg", repo, dir, view)
	if version != "" {
		u += "?v=" + version
	}
	return u
}

// releaseURL is a file attached to the latest release.
func releaseURL(repo, file string) string {
	return fmt.Sprintf("https://github.com/%s/releases/latest/download/%s", repo, file)
}

// mapRow is one map's table row (HTML, so the cell can hold a heading): its hero shot, then title, description,
// watch and download links, and its gallery as thumbnails.
func mapRow(repo, version string, m mapMeta) []string {
	esc := html.EscapeString
	links := []string{}
	if m.video {
		links = append(links, fmt.Sprintf(`▶ <b><a href="%s">Watch the walkthrough</a></b>`, releaseURL(repo, m.dir+"_walkthrough.mp4")))
	}
	links = append(links, fmt.Sprintf(`⬇ <b><a href="%s">Download</a></b>`, releaseURL(repo, m.dir+".zip")),
		fmt.Sprintf(`<a href="maps/%s/">More screenshots</a>`, m.dir))
	var thumbs []string
	for _, v := range m.gallery {
		thumbs = append(thumbs, fmt.Sprintf(`<a href="maps/%s/"><img src="%s" alt="%s" width="130"></a>`,
			m.dir, imgURL(repo, m.dir, v, version), esc(v)))
	}
	return []string{
		"<tr>",
		fmt.Sprintf(`<td width="50%%"><a href="maps/%s/"><img src="%s" alt="%s" width="100%%"></a></td>`,
			m.dir, imgURL(repo, m.dir, m.hero, version), esc(m.title)),
		"<td>",
		fmt.Sprintf(`<h3><a href="maps/%s/">%s</a></h3>`, m.dir, esc(m.title)),
		"<p>" + esc(m.description) + "</p>",
		"<p>" + strings.Join(links, " · ") + "</p>",
		"<p>" + strings.Join(thumbs, " ") + "</p>",
		"</td>",
		"</tr>",
	}
}

func mainBlock(repo, version string, ms []mapMeta) string {
	var lines []string
	feat := -1
	for i, m := range ms {
		if m.featured {
			feat = i
			break
		}
	}
	if feat < 0 && len(ms) > 0 {
		feat = 0
	}
	if feat >= 0 {
		f := ms[feat]
		lines = append(lines, fmt.Sprintf(`<a href="maps/%s/"><img src="%s" alt="%s" width="100%%"></a>`,
			f.dir, imgURL(repo, f.dir, f.banner, version), html.EscapeString(f.title)), "")
	}
	lines = append(lines, "<table>")
	for _, m := range ms {
		lines = append(lines, mapRow(repo, version, m)...)
	}
	return strings.Join(append(lines, "</table>"), "\n")
}

func mapBlock(repo, version string, m mapMeta) string {
	lines := []string{
		"## Screenshots", "",
		"Rendered by CI from `main` after every release.", "",
		"| | |", "|---|---|",
	}
	for i := 0; i < len(m.views); i += 2 {
		var cells []string
		for _, v := range m.views[i:min(i+2, len(m.views))] {
			u := imgURL(repo, m.dir, v, version)
			cells = append(cells, fmt.Sprintf(`<img src="%s" alt="%s" width="400"><br>`+"`%s`", u, v, v))
		}
		for len(cells) < 2 {
			cells = append(cells, "")
		}
		lines = append(lines, "| "+strings.Join(cells, " | ")+" |")
	}
	return strings.Join(lines, "\n")
}

type readmeFile struct {
	path   string
	update func(string) (string, error)
}

func cmdReadme(root string, check bool, version string) (int, error) {
	ms, err := loadMaps(root)
	if err != nil {
		return 1, err
	}
	repo := ghRepo(root)
	if version == "" { // keep the version the README already uses
		if b, err := os.ReadFile(filepath.Join(root, "README.md")); err == nil {
			if m := reImgVersion.FindSubmatch(b); m != nil {
				version = string(m[1])
			}
		}
	}
	files := []readmeFile{{filepath.Join(root, "README.md"), func(t string) (string, error) {
		return replaceBlock(t, "maps", mainBlock(repo, version, ms), false)
	}}}
	for _, m := range ms {
		files = append(files, readmeFile{filepath.Join(root, "maps", m.dir, "README.md"), func(t string) (string, error) {
			return replaceBlock(t, "screenshots", mapBlock(repo, version, m), true)
		}})
	}
	var stale []string
	for _, f := range files {
		old := "# " + filepath.Base(filepath.Dir(f.path)) + "\n"
		if b, err := os.ReadFile(f.path); err == nil {
			old = string(b)
		}
		updated, err := f.update(old)
		if err != nil {
			return 1, err
		}
		if updated == old {
			continue
		}
		rel, _ := filepath.Rel(root, f.path)
		stale = append(stale, rel)
		if !check {
			if err := os.WriteFile(f.path, []byte(updated), 0o644); err != nil {
				return 1, err
			}
		}
	}
	switch {
	case check && len(stale) > 0:
		fmt.Println("README out of date (run `make readme`): " + strings.Join(stale, ", "))
		return 1, nil
	case len(stale) > 0:
		fmt.Println("updated: " + strings.Join(stale, ", "))
	default:
		fmt.Println("READMEs up to date")
	}
	return 0, nil
}
