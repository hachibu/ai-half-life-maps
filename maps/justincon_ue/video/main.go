// Command video renders JustinCon's walkthrough: it opens with a jump from the plane and the slow low-gravity
// float down, then the 'Restore the Power' event in motion (fans, door, messages, alarm, teleport), then, after a
// flash each, the west street's shops (Rewind Video, Elite Comics, Taco Tower and its drive-thru) and a two-story
// house up to its bedroom and out across the roofs. The last shots cross a restored kitchen floor and follow the
// two short passages from the LAN hall to the north-west arcade and east band room. The Ultimate
// reel also visits the guest trail, two homes and the photo lab.
//
//	go run ./maps/justincon_ue/video check     # camera never inside solid
//	go run ./maps/justincon_ue/video render    # build/justincon_ue/video/chunk_*.mp4 (2 workers)
//	go run ./maps/justincon_ue/video audio     # build/justincon_ue/video/audio.wav
//	go run ./maps/justincon_ue/video stills T… # single-frame clips at the given times
//	go run ./maps/justincon_ue/video reel      # build/justincon_ue/justincon_ue_demo.mp4 (40 s, Discord size)
//
// make video MAP=justincon_ue runs check, render and audio, joins them into the full-length film, and cuts the
// walkthrough (reel) from it.
package main

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"sync"

	"halflifemaps/maps/justincon_ue/layout"
	"halflifemaps/tools/bspfile"
	"halflifemaps/tools/mapkit"
	"halflifemaps/tools/mapkit/paint"
	tx "halflifemaps/tools/mapkit/textures"
	"halflifemaps/tools/renderer"
	"halflifemaps/tools/video"
)

const (
	fps, width, height   = 30, 854, 480
	intro                = 13.0 // the opening drop from the jump plane; the tour after it starts here
	tBreaker, tPower     = intro + 5.0, intro + 43.5
	tDoor0               = tPower + 1.5
	doorRise             = 104.0
	doorTime             = 1.0 // the server door travels 104 units at 104 units per second
	doorWait             = 20.0
	tArmoryOpen          = tDoor0 + doorTime
	tGarage              = tPower - 1
	tBoardFrom, tBoardTo = tPower - 2, tArmoryOpen + 1
	tAlarm0, tAlarm1     = tPower + 0.6, tPower + 16.0
	chunkFrames          = 220
)

type key struct {
	t           float64
	eye, target mapkit.V3
}

// segA: street -> breaker 3 -> transformer -> blue house -> reveal -> hall -> server room -> teleport pad.
var segA = []key{
	{0.0, mapkit.V3{-2600, 40, 95}, mapkit.V3{-2950, 200, 80}},
	{2.5, mapkit.V3{-2780, 120, 85}, mapkit.V3{-2950, 200, 75}},
	{4.5, mapkit.V3{-2860, 150, 80}, mapkit.V3{-2944, 200, 70}},
	{6.5, mapkit.V3{-2700, 60, 100}, mapkit.V3{-1500, 100, 100}},
	{10.0, mapkit.V3{-1700, 0, 110}, mapkit.V3{-900, 300, 80}},
	{11.6, mapkit.V3{-1300, 20, 110}, mapkit.V3{-900, 300, 80}}, // stays on the street, in front of Old Ember Bar-B-Q
	{13.0, mapkit.V3{-1100, 250, 120}, mapkit.V3{-835, 410, 40}},
	{15.5, mapkit.V3{-700, 600, 110}, mapkit.V3{0, 640, 90}},
	{18.0, mapkit.V3{250, 650, 80}, mapkit.V3{384, 900, 75}},
	{20.0, mapkit.V3{384, 760, 64}, mapkit.V3{384, 1000, 64}},
	{21.3, mapkit.V3{370, 900, 64}, mapkit.V3{380, 1100, 64}},
	{22.5, mapkit.V3{380, 1080, 64}, mapkit.V3{600, 1150, 60}},
	{23.7, mapkit.V3{570, 1190, 64}, mapkit.V3{300, 1224, -60}},
	{25.0, mapkit.V3{440, 1224, -60}, mapkit.V3{200, 1224, -150}},
	{26.3, mapkit.V3{330, 1190, -116}, mapkit.V3{144, 1000, -140}},
	{27.6, mapkit.V3{300, 960, -116}, mapkit.V3{512, 880, -140}},
	{28.8, mapkit.V3{512, 900, -116}, mapkit.V3{512, 700, -200}},
	{30.0, mapkit.V3{512, 760, -170}, mapkit.V3{512, 500, -260}},
	{31.2, mapkit.V3{512, 640, -250}, mapkit.V3{512, 400, -265}},
	{32.4, mapkit.V3{512, 470, -258}, mapkit.V3{300, 0, -330}},
	{34.0, mapkit.V3{512, 345, -258}, mapkit.V3{-100, -250, -340}},
	{36.0, mapkit.V3{500, 330, -256}, mapkit.V3{-400, -100, -380}},
	{37.5, mapkit.V3{380, 336, -300}, mapkit.V3{0, 200, -400}},
	{39.0, mapkit.V3{220, 300, -398}, mapkit.V3{-320, 16, -110}},
	{41.5, mapkit.V3{-100, 100, -380}, mapkit.V3{-560, -384, -400}},
	{43.0, mapkit.V3{-450, -150, -400}, mapkit.V3{-560, -384, -410}},
	{46.5, mapkit.V3{-560, -300, -400}, mapkit.V3{-560, -560, -420}},
	{48.5, mapkit.V3{-560, -405, -400}, mapkit.V3{-560, -560, -405}},
	{50.0, mapkit.V3{-568, -510, -391}, mapkit.V3{-482, -406, -432}},
	{51.5, mapkit.V3{-560, -420, -395}, mapkit.V3{-560, -250, -400}},
	{52.5, mapkit.V3{-560, -320, -395}, mapkit.V3{-200, -200, -400}},
	{53.6, mapkit.V3{-250, -200, -390}, mapkit.V3{255, -330, -400}},
	{55.5, mapkit.V3{180, -230, -390}, mapkit.V3{255, -330, -420}},
	{56.4, mapkit.V3{250, -300, -366}, mapkit.V3{200, 100, -380}},
	{57.0, mapkit.V3{252, -310, -366}, mapkit.V3{150, 200, -380}},
}

// segB: arrive on the blue house roof -> roof loop -> steam vent -> wide shot.
var segB = []key{
	{57.0, mapkit.V3{384, 1150, 205}, mapkit.V3{384, 700, 150}},
	{59.0, mapkit.V3{384, 1100, 205}, mapkit.V3{0, 0, 60}},
	{61.0, mapkit.V3{700, 1056, 205}, mapkit.V3{1344, 1056, 200}},
	{64.0, mapkit.V3{1300, 1056, 205}, mapkit.V3{1344, 700, 200}},
	{66.0, mapkit.V3{1344, 760, 210}, mapkit.V3{1440, 576, 205}},
	{68.0, mapkit.V3{1440, 500, 210}, mapkit.V3{1440, 0, 205}},
	{70.5, mapkit.V3{1440, 0, 210}, mapkit.V3{1440, -500, 205}},
	{73.0, mapkit.V3{1440, -560, 210}, mapkit.V3{1344, -900, 205}},
	{75.0, mapkit.V3{1344, -900, 210}, mapkit.V3{1100, -1056, 205}},
	{77.5, mapkit.V3{900, -1056, 210}, mapkit.V3{500, -1100, 190}},
	{80.0, mapkit.V3{600, -1250, 260}, mapkit.V3{384, -1316, 30}},
	{82.5, mapkit.V3{430, -1400, 240}, mapkit.V3{384, -1310, 20}},
	{85.0, mapkit.V3{0, -900, 420}, mapkit.V3{0, 0, 0}},
	{88.0, mapkit.V3{-300, -700, 560}, mapkit.V3{0, 100, 0}},
}

// segC: the west street: Rewind Video, Elite Comics, across to Taco Tower, its drive-thru and inside.
var segC = []key{
	{88.0, mapkit.V3{-1760, 60, 90}, mapkit.V3{-2000, 280, 100}},
	{90.0, mapkit.V3{-1968, 140, 70}, mapkit.V3{-1968, 320, 60}},
	{91.8, mapkit.V3{-1968, 240, 66}, mapkit.V3{-2060, 350, 50}},
	{93.6, mapkit.V3{-2002, 300, 66}, mapkit.V3{-2002, 380, 55}},
	{95.0, mapkit.V3{-2002, 245, 66}, mapkit.V3{-1968, 0, 70}},
	{96.6, mapkit.V3{-1968, 120, 70}, mapkit.V3{-2348, 250, 90}},
	{98.4, mapkit.V3{-2348, 100, 80}, mapkit.V3{-2348, 300, 90}},
	{100.0, mapkit.V3{-2348, 240, 70}, mapkit.V3{-2470, 330, 60}},
	{101.8, mapkit.V3{-2348, 330, 66}, mapkit.V3{-2200, 360, 60}},
	{103.4, mapkit.V3{-2348, 250, 70}, mapkit.V3{-2348, 0, 70}},
	{105.0, mapkit.V3{-2348, 60, 90}, mapkit.V3{-2400, -450, 110}},
	{107.0, mapkit.V3{-2150, -220, 90}, mapkit.V3{-2180, -510, 60}},
	{109.0, mapkit.V3{-2110, -650, 80}, mapkit.V3{-2230, -520, 60}},
	{110.2, mapkit.V3{-2150, -330, 80}, mapkit.V3{-2388, -400, 80}},
	{111.4, mapkit.V3{-2388, -300, 80}, mapkit.V3{-2388, -500, 70}},
	{113.0, mapkit.V3{-2388, -440, 66}, mapkit.V3{-2460, -560, 55}},
	{115.5, mapkit.V3{-2388, -460, 66}, mapkit.V3{-2300, -540, 50}},
}

// segD: a two-story house (N1): in the front door, the furnished living room, up the stairs to the bedroom.
var segD = []key{
	{115.5, mapkit.V3{-384, 700, 70}, mapkit.V3{-384, 1056, 170}},
	{117.5, mapkit.V3{-384, 820, 64}, mapkit.V3{-470, 960, 40}},
	{119.5, mapkit.V3{-460, 930, 64}, mapkit.V3{-590, 960, 24}},
	{121.0, mapkit.V3{-430, 1040, 64}, mapkit.V3{-610, 1224, 60}},
	{122.5, mapkit.V3{-590, 1224, 76}, mapkit.V3{-440, 1224, 170}},
	{124.0, mapkit.V3{-440, 1224, 206}, mapkit.V3{-300, 1100, 196}},
	{125.5, mapkit.V3{-384, 1100, 206}, mapkit.V3{-600, 930, 160}},
	{127.0, mapkit.V3{-300, 1056, 206}, mapkit.V3{100, 1056, 206}},
	{128.6, mapkit.V3{-60, 1056, 206}, mapkit.V3{300, 1056, 200}},
	{131.5, mapkit.V3{100, 700, 520}, mapkit.V3{0, 0, 0}},
}

// segPlane follows the center aisle through the open rear cargo ramp. The plane pulls ahead as the camera
// floats down toward the west street, where the ground tour picks up.
var segPlane = []key{
	{0.0, mapkit.V3{125, -467, 878}, mapkit.V3{-350, -480, 847}},
	{2.0, mapkit.V3{-148, -478, 880}, mapkit.V3{-445, -487, 819}},
	{3.3, mapkit.V3{-285, -480, 879}, mapkit.V3{-580, -471, 774}},
	{4.4, mapkit.V3{-326, -480, 846}, mapkit.V3{-715, -430, 592}},
	{5.5, mapkit.V3{-355, -474, 790}, mapkit.V3{-800, -350, 370}},
	{8.0, mapkit.V3{-406, -450, 610}, mapkit.V3{-1000, -100, 120}},
	{11.0, mapkit.V3{-480, -450, 330}, mapkit.V3{-1600, 0, 100}},
	{13.0, mapkit.V3{-650, -500, 170}, mapkit.V3{-2000, 0, 90}},
}

// The fun pack, each shot its own segment (a flash between): round the drive-thru to see the graffiti, man the flak gun, ride the zip
// line, past the Christmas lights and snowmen, through the curtain into Rewind's back room, Taco Tower's jukebox,
// the arcade cabinet into the secret level, and a climb up the water tower, followed by the houses and LAN entrances.
var (
	segTacoTag = []key{
		{131.5, mapkit.V3{-2057, -419, 72}, mapkit.V3{-2240, -482, 65}},
		{133.7, mapkit.V3{-2060, -426, 71}, mapkit.V3{-2240, -518, 63}},
		{136.8, mapkit.V3{-2060, -559, 71}, mapkit.V3{-2240, -533, 63}},
	}
	segFlak = []key{
		{136.8, mapkit.V3{-860, 0, 92}, mapkit.V3{-700, 0, 110}},
		{139.3, mapkit.V3{-850, 6, 92}, mapkit.V3{-380, 280, 720}},
	}
	segZip = []key{
		{139.3, mapkit.V3{384, 900, 210}, mapkit.V3{300, 600, 190}},
		{140.3, mapkit.V3{376, 819, 192}, mapkit.V3{220, 300, 150}},
		{141.6, mapkit.V3{302, 573, 174}, mapkit.V3{150, 100, 120}},
		{142.6, mapkit.V3{236, 353, 158}, mapkit.V3{60, 0, 60}},
		{143.8, mapkit.V3{262, 236, 100}, mapkit.V3{-60, -100, 20}},
	}
	segLights = []key{
		{143.8, mapkit.V3{-600, 600, 90}, mapkit.V3{-300, 805, 120}},
		{146.3, mapkit.V3{600, 600, 90}, mapkit.V3{900, 805, 120}},
	}
	segBack = []key{ // through the curtain in Rewind's back wall into the back room
		{146.3, mapkit.V3{-2008, 440, 66}, mapkit.V3{-2008, 540, 56}},
		{147.5, mapkit.V3{-2008, 510, 64}, mapkit.V3{-2008, 600, 64}},
		{148.8, mapkit.V3{-2060, 580, 66}, mapkit.V3{-1900, 650, 56}},
	}
	segJuke = []key{
		{148.8, mapkit.V3{-2400, -430, 70}, mapkit.V3{-2533, -476, 40}},
		{150.3, mapkit.V3{-2470, -458, 62}, mapkit.V3{-2533, -476, 40}},
	}
	segArcade = []key{
		{150.3, mapkit.V3{640, 240, -404}, mapkit.V3{814, 241, -404}},
		{151.8, mapkit.V3{750, 241, -404}, mapkit.V3{814, 241, -404}},
	}
	segSecret = []key{ // the secret level sits far under the town (fun.go slZ0 -1300)
		{151.8, mapkit.V3{1380, 1080, -1240}, mapkit.V3{1650, 1260, -1266}},
		{154.3, mapkit.V3{1560, 1250, -1246}, mapkit.V3{1400, 1100, -1276}},
	}
	// segTower climbs the water tower in the north-east corner and ends on its balcony, looking over the park.
	segTower = []key{
		{154.3, mapkit.V3{1330, 880, 180}, mapkit.V3{1700, 1240, 420}},
		{155.6, mapkit.V3{1560, 980, 330}, mapkit.V3{1700, 1240, 500}},
		{156.9, mapkit.V3{1660, 1000, 560}, mapkit.V3{1700, 1240, 640}},
		{158.3, mapkit.V3{1620, 1120, 545}, mapkit.V3{1000, 500, 200}},
	}
	// segHouses drives the loop road past the north row, the restyled Tudor and Colonial houses and their parked cars.
	segHouses = []key{
		{158.3, mapkit.V3{-1100, 540, 64}, mapkit.V3{-900, 900, 120}},
		{160.3, mapkit.V3{-400, 540, 64}, mapkit.V3{-200, 900, 120}},
		{162.3, mapkit.V3{400, 540, 64}, mapkit.V3{600, 900, 120}},
		{164.3, mapkit.V3{1000, 540, 64}, mapkit.V3{1250, 900, 120}},
	}
	// segKitchen: a house's kitchen, slowly pushing in on the counter, stove and sink (breaker, charger, stove and sink textures).
	segKitchen = []key{
		{164.3, mapkit.V3{1222, 880, 76}, mapkit.V3{1350, 990, 22}},
		{166.3, mapkit.V3{1236, 892, 74}, mapkit.V3{1352, 1000, 24}},
		{168.0, mapkit.V3{1250, 904, 72}, mapkit.V3{1356, 1010, 26}},
	}
	// segBBQ: Old Ember Bar-B-Q on the west street: the front and its sign, in at the door, down the order line to the
	// counter and its red neon sign, then across the dining room.
	segBBQ = []key{
		{168.0, mapkit.V3{-1420, -60, 130}, mapkit.V3{-1500, 232, 160}},
		{169.6, mapkit.V3{-1440, 120, 80}, mapkit.V3{-1500, 260, 90}},
		{171.0, mapkit.V3{-1472, 262, 100}, mapkit.V3{-1500, 640, 70}},
		{173.2, mapkit.V3{-1472, 400, 100}, mapkit.V3{-1472, 700, 100}},
		{175.0, mapkit.V3{-1250, 300, 90}, mapkit.V3{-1760, 360, 40}},
		{176.5, mapkit.V3{-1300, 330, 90}, mapkit.V3{-1760, 400, 40}},
	}
	// The back of N3's kitchen, looking across the restored floor where the basement stairs used to be.
	segRestoredFloor = []key{
		{176.5, mapkit.V3{1000, 1250, 82}, mapkit.V3{1240, 1115, 24}},
		{177.7, mapkit.V3{1044, 1254, 68}, mapkit.V3{1260, 1122, 22}},
		{179.0, mapkit.V3{1090, 1246, 74}, mapkit.V3{1262, 1076, 24}},
	}
	// Leave the hall's west landing, turn north at the breaker and follow the straight passage to the arcade.
	segWestPassage = []key{
		{179.0, mapkit.V3{-814, 0, -110}, mapkit.V3{-1146, 0, -122}},
		{180.0, mapkit.V3{-1000, 0, -112}, mapkit.V3{-1148, -37, -123}},
		{181.0, mapkit.V3{-1120, 0, -112}, mapkit.V3{-1152, 110, -118}},
		{181.6, mapkit.V3{-1152, 42, -114}, mapkit.V3{-1152, 385, -120}},
		{182.5, mapkit.V3{-1152, 205, -114}, mapkit.V3{-1152, 655, -120}},
		{184.5, mapkit.V3{-1152, 760, -108}, hv("N0", 0, -110, 52)},
	}
	segArcadeRoom = []key{
		{184.5, hv("N0", 0, -250, 70), hv("N0", -90, 20, 40)},
		{186.1, hv("N0", 20, -160, 66), hv("N0", -226, 10, 44)},
		{187.4, hv("N0", 40, -120, 64), hv("N0", -226, 10, 44)},
		{188.7, hv("N0", 100, 20, 60), hv("N0", 215, -130, 36)},
		{189.9, hv("N0", 0, 100, 70), hv("N0", 85, 0, 20)},
		{191.0, hv("N0", 90, 10, 60), hv("N0", 228, 90, 30)},
	}
	// Travel east from the opposite hall landing, through the band-room doorway and up to the stage.
	segBandRoom = []key{
		{191.0, mapkit.V3{866, 0, -110}, mapkit.V3{1280, 0, -116}},
		{192.3, mapkit.V3{1070, 0, -110}, mapkit.V3{1340, 0, -116}},
		{193.4, hv("E", 0, -250, 70), hv("E", -100, 0, 40)},
		{194.5, hv("E", 80, -170, 70), hv("E", -190, -20, 40)},
		{195.5, hv("E", 140, -150, 70), hv("E", -190, -20, 40)},
		{196.5, hv("E", -70, -20, 66), hv("E", -205, -8, 40)},
		{197.5, hv("E", -80, 20, 70), hv("E", -215, 80, 55)},
		{198.5, hv("E", 60, -40, 72), hv("E", -240, -35, 90)},
	}
	// Hand-held passes through the two businesses and two homes, then a
	// slow rise from the model neighbourhood to the developed photo.
	segComics = []key{
		{198.5, mapkit.V3{-2351, 364, 75}, mapkit.V3{-2440, 490, 57}},
		{200.5, mapkit.V3{-2374, 420, 71}, mapkit.V3{-2425, 519, 61}},
		{202.5, mapkit.V3{-2405, 457, 65}, mapkit.V3{-2428, 517, 61}},
	}
	segTape = []key{
		{202.5, mapkit.V3{-2002, 371, 64}, mapkit.V3{-1897, 451, 63}},
		{204.5, mapkit.V3{-1961, 368, 62}, mapkit.V3{-1892, 437, 61}},
		{206.5, mapkit.V3{-1951, 424, 63}, mapkit.V3{-1895, 437, 62}},
	}
	segParlour = []key{
		{206.5, mapkit.V3{396, 901, 67}, mapkit.V3{210, 1024, 46}},
		{208.5, mapkit.V3{356, 948, 66}, mapkit.V3{238, 981, 53}},
		{210.5, mapkit.V3{320, 1020, 66}, mapkit.V3{151, 1110, 73}},
	}
	segFilm = []key{
		{210.5, mapkit.V3{-284, 1103, 68}, mapkit.V3{-213, 1255, 55}},
		{212.5, mapkit.V3{-249, 1120, 61}, mapkit.V3{-199, 1255, 48}},
		{214.5, mapkit.V3{-227, 1160, 63}, mapkit.V3{-209, 1242, 26}},
	}
	segExhibit = []key{
		{214.5, mapkit.V3{-1786, -1109, -1140}, mapkit.V3{-1650, -993, -1191}},
		{217, mapkit.V3{-1728, -1125, -1157}, mapkit.V3{-1667, -975, -1187}},
		{219, mapkit.V3{-1680, -1143, -1165}, mapkit.V3{-1680, -826, -1150}},
		{221, mapkit.V3{-1680, -1055, -1138}, mapkit.V3{-1680, -800, -1130}},
	}
	funSegs = [][]key{
		segTacoTag, segFlak, segZip, segLights, segBack, segJuke, segArcade, segSecret, segTower, segHouses, segKitchen, segBBQ,
		segRestoredFloor, segWestPassage, segArcadeRoom, segBandRoom, segComics, segTape, segParlour, segFilm, segExhibit,
	}
)

// hv is a point in a house's local coordinates (z above the basement floor, -176) in the world.
func hv(house string, x, y, z float64) mapkit.V3 {
	for _, h := range layout.Houses {
		if h.Name == house {
			wx, wy := layout.L2W(h, x, y)
			return mapkit.V3{wx, wy, -176 + z}
		}
	}
	panic("no house " + house)
}

// The tour's parts were written from 0; they play after the opening drop.
func init() {
	for _, sg := range append([][]key{segA, segB, segC, segD}, funSegs...) {
		for i := range sg {
			sg[i].t += intro
		}
	}
}

// segs are the walkthrough's parts in order; each after the first opens with a flash.
var segs = append([][]key{segPlane, segA, segB, segC, segD}, funSegs...)

// dur is the full-length film (the last segment's last key plus the opening drop: package vars are set before init
// shifts the keys).
var dur = func() float64 { return segExhibit[len(segExhibit)-1].t + intro }()

// The plane flies its loop once you've jumped (as in the game: a func_tracktrain on an oval of 24 path_tracks,
// plane.go): it waits at the start while the camera's in the cabin, then sets off at its start speed. Its yaw
// uses the same forward look-ahead as the moving train.
const planeGo = 3.2

var track = func() []mapkit.V3 {
	var p []mapkit.V3
	for k := range layout.FlightNodes + 1 {
		x, y := layout.FlightTrackPoint(k % layout.FlightNodes)
		p = append(p, mapkit.V3{x, y, layout.FlightAltitude})
	}
	return p
}()

// along is the point s units along the loop.
func along(s float64) mapkit.V3 {
	per := 0.0
	for i := range layout.FlightNodes {
		per += track[i+1].Sub(track[i]).Norm()
	}
	s = math.Mod(math.Mod(s, per)+per, per)
	for i := range layout.FlightNodes {
		l := track[i+1].Sub(track[i]).Norm()
		if s <= l {
			return track[i].Add(track[i+1].Sub(track[i]).Mul(s / l))
		}
		s -= l
	}
	return track[0]
}

// planeAt is the plane's origin and yaw at time t.
func planeAt(t float64) (mapkit.V3, float64) {
	s := layout.FlightSpeed * max(0, t-planeGo)
	d := along(s + layout.FlightLookahead).Sub(along(s))
	return along(s), math.Atan2(d[1], d[0]) + math.Pi // the engine turns a tracktrain's model half a turn (plane.go: turnBrush)
}

func catmull(p0, p1, p2, p3 mapkit.V3, u float64) mapkit.V3 {
	var o mapkit.V3
	for i := range 3 {
		o[i] = 0.5 * ((2 * p1[i]) + (-p0[i]+p2[i])*u + (2*p0[i]-5*p1[i]+4*p2[i]-p3[i])*u*u + (-p0[i]+3*p1[i]-3*p2[i]+p3[i])*u*u*u)
	}
	return o
}

// cam is the camera's eye and target at time t: a Catmull-Rom path through the keys, eased a little.
func cam(t float64) (eye, target mapkit.V3) {
	// Cut to the stage as teammates bring the last two breakers online.
	if t >= tBoardFrom && t < tBoardTo {
		return mapkit.V3{12, -110, -335}, mapkit.V3{0, -378, -339}
	}
	k := segs[0]
	for _, sg := range segs[1:] {
		if t >= sg[0].t {
			k = sg
		}
	}
	t = min(max(t, k[0].t), k[len(k)-1].t-1e-6)
	i := 0
	for j := range len(k) - 1 {
		if k[j].t <= t {
			i = j
		}
	}
	u := (t - k[i].t) / (k[i+1].t - k[i].t)
	u = u*u*(3-2*u)*0.35 + u*0.65
	g := func(j int) key { return k[min(max(j, 0), len(k)-1)] }
	return catmull(g(i-1).eye, g(i).eye, g(i+1).eye, g(i+2).eye, u), catmull(g(i-1).target, g(i).target, g(i+1).target, g(i+2).target, u)
}

func doorH(t float64) float64 {
	switch {
	case t < tDoor0:
		return 0
	case t < tDoor0+doorTime:
		return doorRise * (t - tDoor0) / doorTime
	}
	t2 := t - (tDoor0 + doorTime + doorWait)
	if t2 < 0 {
		return doorRise
	}
	return max(0, doorRise-doorRise*t2/doorTime)
}

func fade(t, t0, hold float64) float64 {
	const fin, fout = 0.15, 0.6
	switch {
	case t < t0 || t > t0+fin+hold+fout:
		return 0
	case t < t0+fin:
		return (t - t0) / fin
	case t < t0+fin+hold:
		return 1
	}
	return 1 - (t-t0-fin-hold)/fout
}

func rz(a float64) [3][3]float64 {
	c, s := math.Cos(a), math.Sin(a)
	return [3][3]float64{{c, -s, 0}, {s, c, 0}, {0, 0, 1}}
}

// message is an on-screen game_text: its text layer and glow, drawn once and blended in while it shows.
type message struct {
	lay, glow      *paint.Arr
	x0, x1, y0, y1 int // dark caption backing keeps letters legible over the neon
}

func mapMessage(m *bspfile.BSP, name string, y float64, c paint.Col) (message, error) {
	var msg string
	for _, ent := range m.Entities {
		if ent.Get("classname") == "game_text" && ent.Get("targetname") == name {
			msg = ent.Get("message")
			break
		}
	}
	if msg == "" {
		return message{}, fmt.Errorf("%w: %s", errMissingText, name)
	}
	lay := paint.NewCanvas(width, height, paint.Col{})
	size := 22.0
	size *= min(1, (width-40)/tx.Bold(size).Length(msg))
	face := tx.Bold(size)
	cy := int(height * y)
	lay.Text(width/2, float64(cy), msg, c, face, "mm")
	padX, padY := int(face.Length(msg)/2)+8, int(size/2)+6
	return message{lay.Arr(), lay.Blur(3).Arr(), width/2 - padX, width/2 + padX, cy - padY, cy + padY}, nil
}

func (m message) draw(img []byte, alpha float64) {
	if alpha <= 0 {
		return
	}
	for y := m.y0; y < m.y1; y++ {
		for i := (width*y + m.x0) * 3; i < (width*y+m.x1)*3; i++ {
			v := float64(img[i])*(1-0.65*alpha) + (m.glow.P[i]*0.8+m.lay.P[i])*alpha
			img[i] = uint8(min(max(v, 0), 255))
		}
	}
}

type paths struct{ bd, vid, bsp, valve string }

func getPaths() (paths, error) {
	bd, err := mapkit.BuildDir("justincon_ue")
	if err != nil {
		return paths{}, err
	}
	p := paths{bd, filepath.Join(bd, "video"), filepath.Join(bd, "justincon_ue.bsp"), filepath.Join(bd, "valve")}
	return p, os.MkdirAll(p.vid, 0o750)
}

// inReel is whether frame fr is inside one of the reel's clips (a few frames either side). Only those frames are rendered: the
// walkthrough is cut from the film, and the rest of the film is never seen (black frames stand in, so the timeline is intact).
func inReel(fr int) bool {
	t := float64(fr) / fps
	for _, c := range reel {
		if c.From-0.15 <= t && t <= c.To+0.15 {
			return true
		}
	}
	return false
}

// blankChunk is a chunk of black frames, encoded the same way as a rendered one (so the chunks still join with -c copy).
func blankChunk(n int, out string) error {
	tmp := out[:len(out)-4] + ".part.mp4"
	cmd := exec.CommandContext(context.Background(), "ffmpeg", "-y", "-loglevel", "error", "-f", "lavfi", //nolint:gosec // a fixed program with this program's own arguments
		"-i", fmt.Sprintf("color=c=black:s=%dx%d:r=%d", width, height, fps), "-frames:v", strconv.Itoa(n),
		"-c:v", "libx264", "-crf", "19", "-preset", "veryfast", "-pix_fmt", "yuv420p", tmp)
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return err
	}
	return os.Rename(tmp, out)
}

func renderChunk(p paths, ci, f0, f1 int, out string) error {
	needed := 0
	for fr := f0; fr < f1; fr++ {
		if inReel(fr) {
			needed++
		}
	}
	if needed == 0 {
		return blankChunk(f1-f0, out)
	}
	r, err := renderer.New(p.bsp, p.valve)
	if err != nil {
		return err
	}
	door := -1
	var aircraft []int
	type fan struct {
		mi    int
		speed float64
	}
	var fans []fan
	for mi, kv := range r.MInfo {
		if kv["targetname"] == "server_door" {
			door = mi
		}
		if kv["targetname"] == "plane" || kv["targetname"] == "plane_rotors" {
			aircraft = append(aircraft, mi)
		}
		if kv["classname"] == "func_rotating" {
			sp, _ := strconv.ParseFloat(kv["speed"], 64)
			fans = append(fans, fan{mi, sp})
		}
	}
	if door < 0 {
		return errNoDoor
	}
	panels, err := matchBoard(r)
	if err != nil {
		return err
	}
	breaker, err := mapMessage(r.M, "breaker_credit", 0.91, paint.Col{255, 220, 90})
	if err != nil {
		return err
	}
	power, err := mapMessage(r.M, "msg_power", 0.09, paint.Col{255, 90, 200})
	if err != nil {
		return err
	}
	tmp := out[:len(out)-4] + ".part.mp4"
	args := []string{
		"-y", "-loglevel", "error", "-f", "rawvideo", "-pix_fmt", "rgb24",
		"-s", fmt.Sprintf("%dx%d", width, height), "-r", strconv.Itoa(fps), "-i", "-", "-c:v", "libx264", "-crf", "19",
		"-preset", "veryfast", "-pix_fmt", "yuv420p", tmp,
	}
	cmd := exec.CommandContext(context.Background(), "ffmpeg", args...) //nolint:gosec // a fixed program with this program's own arguments
	cmd.Stderr = os.Stderr
	in, err := cmd.StdinPipe()
	if err != nil {
		return err
	}
	if err := cmd.Start(); err != nil {
		return err
	}
	black := make([]byte, width*height*3)
	for fr := f0; fr < f1; fr++ {
		if !inReel(fr) {
			if _, err := in.Write(black); err != nil {
				return err
			}
			continue
		}
		t := float64(fr) / fps
		eye, tgt := cam(t)
		dyn := map[int]renderer.Transform{door: {R: renderer.Identity, T: [3]float64{0, 0, doorH(t)}}}
		for _, plane := range aircraft {
			at, yaw := planeAt(t)
			dyn[plane] = renderer.Transform{R: rz(yaw), T: at}
		}
		for _, f := range fans {
			dyn[f.mi] = renderer.Transform{R: rz(f.speed * t * math.Pi / 180), T: r.MOrigin[f.mi]}
		}
		for _, p := range panels {
			r.M.TexInfo[p.ti].Miptex = p.frame(t)
		}
		img := r.Frame(eye, tgt, t, width, height, 80, dyn)
		video.AutoExpose(img) // the blackout and the night shots are lifted to a readable level
		breaker.draw(img, max(fade(t, tBreaker, 3), fade(t, tGarage, 3), fade(t, tPower, 3)))
		power.draw(img, fade(t, tArmoryOpen, 5))
		fl := 0.0
		for _, sg := range segs[1:] { // the teleport flash, and one at each later cut
			fl = max(fl, 1-math.Abs(t-sg[0].t)/0.35)
		}
		if fl > 0 {
			for i, v := range img {
				img[i] = uint8(min(max(float64(v)*(1-fl)+255*fl, 0), 255))
			}
		}
		if _, err := in.Write(img); err != nil {
			return err
		}
		if fr%30 == 0 {
			fmt.Printf("chunk %d frame %d/%d\n", ci, fr-f0, f1-f0)
		}
	}
	if err := in.Close(); err != nil {
		return err
	}
	if err := cmd.Wait(); err != nil {
		return err
	}
	return os.Rename(tmp, out)
}

var (
	errNoDoor      = errors.New("no server_door in the map")
	errMissingText = errors.New("missing walkthrough game_text")
)

func render(p paths) error {
	nfr := int(dur * fps)
	type job struct {
		ci, f0, f1 int
		out        string
	}
	jobs := make(chan job)
	errs := make(chan error, 2)
	var wg sync.WaitGroup
	for range 2 {
		wg.Go(func() {
			for j := range jobs {
				if err := renderChunk(p, j.ci, j.f0, j.f1, j.out); err != nil {
					errs <- err
					return
				}
				fmt.Println("done", j.out)
			}
		})
	}
	for i, s := 0, 0; s < nfr; i, s = i+1, s+chunkFrames {
		out := filepath.Join(p.vid, fmt.Sprintf("chunk_%02d.mp4", i))
		if _, err := os.Stat(out); err == nil {
			continue
		}
		jobs <- job{i, s, min(s+chunkFrames, nfr), out}
	}
	close(jobs)
	wg.Wait()
	close(errs)
	return <-errs
}

func readWAV(path string) ([]float64, error) {
	d, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	for i := 12; i+8 <= len(d); {
		id, n := string(d[i:i+4]), int(binary.LittleEndian.Uint32(d[i+4:]))
		if id == "data" {
			x := make([]float64, n/2)
			for k := range x {
				x[k] = float64(int16(binary.LittleEndian.Uint16(d[i+8+2*k:]))) / 32768 //nolint:gosec // 16-bit PCM is signed
			}
			return x, nil
		}
		i += 8 + n + n%2
	}
	return nil, fmt.Errorf("%w: %s", errNoData, path)
}

var errNoData = errors.New("no data chunk")

// interp is numpy.interp: linear between the points (xs ascending), clamped at the ends.
func interp(x float64, xs, ys []float64) float64 {
	if x <= xs[0] {
		return ys[0]
	}
	for i := 1; i < len(xs); i++ {
		if x <= xs[i] {
			return ys[i-1] + (ys[i]-ys[i-1])*(x-xs[i-1])/(xs[i]-xs[i-1])
		}
	}
	return ys[len(ys)-1]
}

// audio mixes the map's own loops the way the camera hears them: wind outdoors, fans down in the hall, the alarm
// while it sounds, and a low thump when the transformer blows.
func audio(p paths) error {
	const sr = 22050
	n := int(dur * sr)
	snd := filepath.Join(p.valve, "sound", "justincon_ue")
	var loops [6][]float64
	for i, f := range []string{"wind_loop.wav", "fans_loop.wav", "alarm.wav", "jukebox.wav", "bandtune.wav", "arcade.wav"} {
		x, err := readWAV(filepath.Join(snd, f))
		if err != nil {
			return err
		}
		loops[i] = x
	}
	type room struct{ x0, y0, x1, y1, z0, z1 float64 } // indoors: the wind is muffled
	var rooms []room
	for _, h := range layout.Houses {
		f := layout.Footprint(h)
		rooms = append(rooms, room{f[0], f[1], f[2], f[3], 0, layout.Top(h)})
	}
	rooms = append(rooms, room{-2560, 200, -2144, 392, 0, 144}, room{-2112, 200, -1872, 392, 0, 144}, // the comic and video shops
		room{-2560, -620, -2240, -380, 0, 144}, room{-300, -536, 300, -424, 820, 924}, // Taco Tower, the plane's cabin
		room{-1872, 248, -1752, 392, 0, 144}, room{1300, 1000, 1700, 1400, 960, 1100}) // Rewind's back room, the secret level
	var ts, gw, gf, ga []float64
	for k := 0; float64(k)*0.1 < dur+0.1; k++ {
		t := float64(k) * 0.1
		eye, _ := cam(t)
		z := eye[2]
		indoor := false
		for _, b := range rooms {
			indoor = indoor || (b.x0 <= eye[0] && eye[0] <= b.x1 && b.y0 <= eye[1] && eye[1] <= b.y1 && b.z0 <= z && z <= b.z1)
		}
		w := 1.0
		if indoor {
			w = 0.45
		}
		ts = append(ts, t)
		gw = append(gw, w*min(max(1+min(z, 0)/140, 0), 1))
		f := min(max((-z-90)/170, 0), 1)
		if z < 0 && eye[1] > 850 {
			f += 0.25
		}
		gf = append(gf, f)
		a := 0.0
		if tAlarm0 <= t && t <= tAlarm1 {
			a = 0.15
			if z < -200 {
				a = 0.55
			}
		}
		ga = append(ga, a)
	}
	mix := make([]float64, n)
	for i := range mix {
		t := float64(i) / sr
		mix[i] = loops[0][i%len(loops[0])]*interp(t, ts, gw)*0.8 + loops[1][i%len(loops[1])]*interp(t, ts, gf)*0.9 +
			loops[2][i%len(loops[2])]*interp(t, ts, ga) +
			loops[3][i%len(loops[3])]*jukeGain(t)*0.8 +
			loops[4][i%len(loops[4])]*segGain(t, segBandRoom)*0.7 + loops[5][i%len(loops[5])]*segGain(t, segArcadeRoom)*0.5
	}
	// distant transformer explosion: a low thump
	k0, l := int((tPower+0.2)*sr), int(1.2*sr)
	r := rand.New(rand.NewPCG(3, 0)) //nolint:gosec // sound design, not security
	burst := make([]float64, l)
	for i := range burst {
		burst[i] = r.NormFloat64() * math.Exp(-float64(i)/(0.25*sr))
	}
	for i := range l { // moving average over 60 samples (numpy's convolve "same"), times 2.5
		s := 0.0
		for j := i - 30; j < i+30; j++ {
			if j >= 0 && j < l {
				s += burst[j]
			}
		}
		if k0+i < n {
			mix[k0+i] += s / 60 * 2.5 * 0.5
		}
	}
	return mapkit.WriteWAV(filepath.Join(p.vid, "audio.wav"), mix, sr)
}

// Follow the cargo jump and the server-room challenge with a few clues
// to the uninvited guest. No new states are forced in these static rooms.
var reel = []video.Clip{
	{From: 0, To: 9, Speed: 1.5},
	{From: tBoardFrom, To: tBoardTo, Speed: 1},
	{From: 194, To: 201.5, Speed: 1.25},
	{From: 198.5 + intro, To: 221 + intro, Speed: 1},
}

// jukeGain is the jukebox music's level: up while the camera's at Taco Tower's jukebox (segJuke).
func jukeGain(t float64) float64 { return segGain(t, segJuke) }

// segGain is 1 while the camera is in the segment, fading over 0.3 s at both ends (the band's song, the arcade's bleeps).
func segGain(t float64, sg []key) float64 {
	t0, t1 := sg[0].t, sg[len(sg)-1].t
	return min(max(min(t-t0, t1-t)/0.3, 0), 1)
}

func check(p paths) error {
	if err := video.CheckReel(reel); err != nil {
		return err
	}
	r, err := renderer.New(p.bsp, p.valve)
	if err != nil {
		return err
	}
	var bad []float64
	for f := range int(dur * fps) {
		t := float64(f) / fps
		if eye, _ := cam(t); r.Solid(eye) {
			bad = append(bad, math.Round(t*100)/100)
		}
	}
	fmt.Println("camera-in-solid frames:", len(bad), bad[:min(len(bad), 40)])
	return nil
}

func run(args []string) error {
	if len(args) == 0 {
		return errUsage
	}
	p, err := getPaths()
	if err != nil {
		return err
	}
	switch args[0] {
	case "check":
		return check(p)
	case "render":
		return render(p)
	case "audio":
		return audio(p)
	case "reel":
		return video.Reel(filepath.Join(p.vid, "full.mp4"), filepath.Join(p.bd, "justincon_ue_demo.mp4"), reel)
	case "stills":
		for _, a := range args[1:] {
			t, err := strconv.ParseFloat(a, 64)
			if err != nil {
				return err
			}
			f := int(t * fps)
			if err := renderChunk(p, 0, f, f+1, filepath.Join(p.vid, fmt.Sprintf("still_%05.1f.mp4", t))); err != nil {
				return err
			}
		}
		return nil
	}
	return errUsage
}

var errUsage = errors.New("usage: video check|render|audio|reel|stills T")

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "video:", err)
		os.Exit(1)
	}
}
