package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

var (
	errNoRegistry = errors.New("this map has no feature.go (zone-based maps add a zone_<name>.go instead; see AGENTS.md)")
	errBadName    = errors.New("the feature name must be lower-case letters and digits, starting with a letter")
	errExists     = errors.New("that file already exists")
)

var reFeatureName = regexp.MustCompile(`^[a-z][a-z0-9]*$`)

const featureTemplate = `package main

import (
	"halflifemaps/tools/mapkit"
	tx "halflifemaps/tools/mapkit/textures"
)

// TITLE: say in one sentence what a player sees (this line shows up in docs/CODEMAP.md).
func init() {
	register(feature{
		name:     "NAME",
		textures: NAMETextures,
		models:   writeTITLEModels,
		build:    (*gen).buildTITLE,
		views:    []mapkit.View{view("NAME", 0, 0, 100, 100, 0, 80)}, // eye x y z, then the point it looks at: aim it at the feature
	})
}

func NAMETextures(add func(string, tx.Draw)) {
	// add("NAME_FLOOR", tx.Solid(16, 16, col{200, 200, 200})) // names must be unique in the whole WAD
}

func writeTITLEModels(valve string) error {
	// studio models and sprites go under valve/models/<map>/ (see propmodel.go for a complete example)
	return nil
}

func (g *gen) buildTITLE() {
	// g.w holds solid brushes, g.decor decoration; g.point adds a point entity, g.bent a brush entity.
	// A round prop is a studio model in an invisible box, not brushes (the map has few leafs left).
}
`

// cmdNewFeature writes maps/MAP/NAME.go: a registered feature with every hook stubbed, to fill in.
func cmdNewFeature(root, mapName, name string) error {
	if !reFeatureName.MatchString(name) {
		return errBadName
	}
	dir := filepath.Join(root, "maps", mapName)
	if _, err := os.Stat(filepath.Join(dir, "feature.go")); err != nil {
		return errNoRegistry
	}
	path := filepath.Join(dir, name+".go")
	if _, err := os.Stat(path); err == nil {
		return fmt.Errorf("%w: %s", errExists, path)
	}
	s := strings.ReplaceAll(featureTemplate, "TITLE", strings.ToUpper(name[:1])+name[1:])
	s = strings.ReplaceAll(s, "NAME", name)
	if err := os.WriteFile(path, []byte(s), 0o644); err != nil {
		return err
	}
	fmt.Printf("wrote %s: fill it in, then make quick MAP=%s\n", path, mapName)
	return nil
}
