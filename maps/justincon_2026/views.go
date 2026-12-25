package main

import "halflifemaps/tools/mapkit"

// views are the preview shots (name, eye, target); make views MAP=justincon_2026 renders them.
func views() []mapkit.View {
	v := func(name string, ex, ey, ez, tx, ty, tz float64) mapkit.View {
		return mapkit.View{Name: name, Eye: mapkit.V3{ex, ey, ez}, Target: mapkit.V3{tx, ty, tz}}
	}
	return append([]mapkit.View{
		v("street", -1700, -40, 70, 0, 300, 80), v("bluehouse", 384, 560, 60, 384, 1000, 90),
		v("twoStory", -150, 560, 130, -384, 1056, 170), v("bedroom", -234, 936, 200, -584, 906, 160),
		v("stairsUp", -324, 1116, 50, -584, 1180, 100), v("eliteComics", -2348, -200, 90, -2348, 260, 120), v("comicsInside", -2240, 240, 76, -2480, 345, 55),
		v("tacoTower", -2150, 40, 110, -2400, -480, 110), v("driveThru", -2080, -780, 90, -2230, -500, 60),
		v("tacoPickup", -2388, -408, 66, -2390, -470, 4),
		v("tacoInside", -2290, -425, 72, -2460, -570, 60),
		v("jumpPlane", 700, -1380, 700, 0, -480, 870), v("planeCabin", 280, -450, 880, -200, -520, 850),
		v("planeDoor", 80, -450, 875, 80, -880, 500), v("jumpSign", 16, -460, 898, 16, -536, 898),
		v("cargoRamp", 560, -620, 851, 267, -480, 856),
		v("cockpitRoof", -421, -545, 984, -227, -480, 895),
		v("moonlitPines", 655, -1500, 264, 975, -2028, 409),
		v("flightSnow", -180, -480, 1004, -1030, -540, 909),
		v("gridCabinet", -1016, 294, 98, -835, 410, 40),
		v("battleaxeTV", -1193, 946, 64, -1123, 946, 56),
		v("propeller", -330, -160, 935, -163, -250, 905), v("boardingPad", 0, 140, 70, 0, 370, 60),
		v("flakGun", -690, 90, 95, -800, 0, 62), v("westStreetEnd", -2630, -8, 68, -2984, -68, 36),
		v("tacoGraffiti", -2060, -426, 71, -2240, -515, 67),
		v("zipLine", 150, 200, 110, 384, 846, 200),
		v("tvRoom", -1302, 946, 60, -1117, 946, 56),
		v("jukebox", -2420, -440, 70, -2533, -476, 40), v("backRoom", -2090, 580, 70, -1890, 650, 50),
		v("arcadeReturn", arcX0-120, (arcY0+arcY1)/2, hf+64, 0, (arcY0+arcY1)/2, hf+64),
		v("arcade", 664, 240, -404, 814, 241, -404), v("secretLevel", 1380, 1080, -1240, 1650, 1260, -1266),
		v("dryRoadCorner", 770, 390, 90, 1024, 576, 0), v("lanNames", -590, 10, -404, -490, -100, -432),
		v("livingRoom", 1152, 920, 66, 922, 966, 24), v("kitchen", 1222, 880, 76, 1350, 990, 22),
		v("rewindVideo", -1790, 70, 100, -2000, 270, 110), v("rewindInside", -1960, 230, 76, -2080, 370, 50),
		v("rewindCounter", -1936, 345, 72, -1912, 240, 38), v("comicsCounter", -2330, 330, 70, -2160, 290, 50),
		v("minivan", 400, -540, 90, 560, -650, 40), v("minivanFront", 760, -760, 80, 560, -650, 40), v("rink", -700, -520, 120, 0, 0, 20), v("roofs", -1250, 1150, 210, 400, 1000, 160),
		v("compRoom", 500, 1080, -130, 250, 900, -150), v("reveal", 512, 340, -270, -100, -250, -300),
		v("hall", -700, 300, -330, 300, -200, -380), v("handles", -480, 284, -400, -480, 144, -425),
		v("restoredFloor", 1044, 1254, 68, 1260, 1122, 22), // N3 kitchen, across the former stairwell
		v("serverroom", -560, -250, -400, -560, -560, -420), v("farend", -1400, 0, 80, -3000, 0, 120),
		v("fieldGauss", fieldGaussX+420, fieldGaussY-420, 110, fieldGaussX, fieldGaussY, 10), // the gauss under its lamp
		v("fieldEgon", fieldEgonX+420, fieldEgonY+420, 110, fieldEgonX, fieldEgonY, 10),      // the egon under its lamp
		// 8-unit stairs
		v("basementStairs", 234, 1224, -120, 584, 1224, -30), v("hallStairs", -690, 360, -390, -792, 40, -190), v("crescentDoor", 690, -360, -390, 792, -40, -190),
		v("kitchenStairs", 484, 996, 60, 606, 1184, 0), v("serverDoor", -510, -130, -400, -510, -384, -415), v("serverExitPad", -568, -516, -391, -482, -406, -430),
		v("stageSteps", 0, -60, -415, 0, -280, -455), v("roofStairs", -1620, 820, 100, -1440, 1110, 50),
		// snowfall against the sky and the north row, from the park
		v("snowfall", -300, 250, 40, 300, 900, 260),
		// eye height: the loop road up to the north-west corner, and a LAN desk from its chair
		v("fuseReset", 125, 683, 63, 12, 720, 62), v("streetCorner", -1100, -150, 64, -960, 700, 0), v("lanDesk", -480, 236, -400, -480, 186, -432),
		// house and car exteriors up close: a parked car, and a house corner's eaves, trim and windows
		v("parkedCar", -330, 560, 64, -480, 650, 40), v("houseCorner", -720, 690, 64, -600, 860, 120),
		// the whole street from the east end: about 4900 units, past the game's default 4096 draw distance
		v("longStreet", 1800, 0, 300, -3000, 0, 100),
		// the three shops, deeper now: from the door to the back, and the side or back doors
		v("comicsDeep", -2348, 236, 80, -2350, 540, 60), v("comicsSideDoor", -2300, 362, 70, -2570, 362, 60),
		v("rewindDeep", -1968, 236, 80, -2000, 540, 60), v("rewindBackDoor", -2008, 480, 70, -2008, 580, 50), v("backRoomYard", -2008, 640, 70, -2008, 740, 50), v("endiTag", -1884, 755, 64, -1940, 696, 56),
		v("tacoDining", -2400, -410, 80, -2400, -690, 60), v("tacoSideDoor", -2380, -568, 70, -2570, -568, 60),
		v("lanRearPickups", -650, -285, -378, -80, -232, -450), v("rinkPickup", -40, -96, 52, -192, -144, 12),
		v("arcadeSpawn", -1296, 928, bf+64, -1152, 833, bf+48),
		v("arcadeStreetSpawn", -1320, 764, 65, -1000, 834, 81),
		v("blueHouseSpawn", 320, 896, 65, 384, 1000, 76), // the porch start, moved just inside the blue house
		v("hallSpawn", 160, 0, hf+65, 160, 300, hf+40),   // the one hall start, in the centre aisle
		v("bandRoomSpawn", 1404, -90, bf+65, 1404, 100, bf+55),
		v("bluePassageSpawn", 512, 520, -255, 512, 320, -266),
		v("southwestSkyDrop", -550, -300, 748, 0, 0, 10),
		v("northeastSkyDrop", 550, 300, 748, 0, 0, 10),
		v("arcadeSideMP5", -1516, 814, 66, -1440, 872, 10),
		v("bandSofaShotgun", 1504, -190, -116, 1404, -204, -166),
		v("emberSideHealth", -1312, 504, 68, -1232, 512, 12),
	}, featureViews()...)
}
