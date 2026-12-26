package main

import tx "halflifemaps/tools/mapkit/textures"

// The server armory supplies each visitor during a single 20-second window.
const (
	armoryWindow  = 20
	texArmoryExit = "ARMORY_EXIT"
)

func init() {
	register(feature{
		name: "server room exit sign",
		textures: func(add func(string, tx.Draw)) {
			add(texArmoryExit, plate("HALL EXIT", col{218, 255, 232}, col{18, 66, 47}, 22))
		},
	})
}
