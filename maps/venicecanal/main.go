// Command venicecanal generates a stretch of Venice's Grand Canal for Half-Life deathmatch: a green canal lined
// with painted palazzi, five bridges (two of them covered), gondolas that sail up and down, stone railings to
// duck behind, and a few buildings you can walk into, all under a blue, sunny sky.
//
//	go run ./maps/venicecanal    (or: make build MAP=venicecanal)
package main

import (
	"path/filepath"

	"halflifemaps/tools/mapkit"
	"halflifemaps/tools/mapkit/textures"
)

const name = "venicecanal"

func main() {
	p := mapkit.ZoneMap(textures.Emissive, "message", "Venice Canal", "skyname", name)
	zones := p.Generate
	p.Generate = func(out string) error {
		if err := zones(out); err != nil {
			return err
		}
		return writeSkybox(filepath.Join(out, "valve", "gfx", "env", name))
	}
	mapkit.Main(p)
}
