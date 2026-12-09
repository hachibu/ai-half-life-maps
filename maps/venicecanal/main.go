// Command venicecanal generates a stretch of Venice's Grand Canal for Half-Life deathmatch: a green canal lined
// with painted palazzi, five bridges (two of them covered), gondolas you can hop across, stone railings to duck
// behind, and a few buildings you can walk into.
//
//	go run ./maps/venicecanal    (or: make build MAP=venicecanal)
package main

import (
	"halflifemaps/tools/mapkit"
	"halflifemaps/tools/mapkit/textures"
)

func main() {
	mapkit.Main(mapkit.ZoneMap(textures.Emissive, "message", "Venice Canal", "skyname", "desert"))
}
