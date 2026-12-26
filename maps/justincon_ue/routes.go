package main

import (
	"slices"

	"halflifemaps/maps/justincon_ue/layout"
	"halflifemaps/tools/mapkit"
)

// routes are the walks that must stay passable (make test MAP=justincon_ue walks them).
func routes() []mapkit.Route {
	cat := func(parts ...[]mapkit.V2) []mapkit.V2 {
		var out []mapkit.V2
		for _, p := range parts {
			out = append(out, p...)
		}
		return out
	}
	r := func(name string, z float64, pts ...[]mapkit.V2) mapkit.Route {
		return mapkit.Route{Name: name, FloorZ: z, Points: cat(pts...)}
	}
	p := func(v ...float64) []mapkit.V2 {
		out := make([]mapkit.V2, 0, len(v)/2)
		for i := 0; i+1 < len(v); i += 2 {
			out = append(out, mapkit.V2{v[i], v[i+1]})
		}
		return out
	}
	housePath := func(name string, xy ...float64) []mapkit.V2 {
		h := houseNamed(name)
		pts := p(xy...)
		for i, pt := range pts {
			pts[i][0], pts[i][1] = layout.L2W(h, pt[0], pt[1])
		}
		return pts
	}
	downstairs := func(name string) []mapkit.V2 {
		// Front porch, round the kitchen rail, then down the full flight.
		return housePath(name, 0, -240, -20, -170, -20, 40, 120, 60, 222, 90, 222, 168, -80, 168)
	}
	// Each path starts on the street and meets the others in the centre aisle of the LAN hall.
	arcade := cat(p(-1120, 688), downstairs("N0"), housePath("N0", -100, 168, -100, -100, 0, -150, 0, -260),
		p(-1152, 0, -792, 0, -792, 345, -700, 345, -700, 20, 0, 20))
	blue := cat(p(300, 688, 300, 740), downstairs("N2"), housePath("N2", -100, 168, -100, 0, 128, -150),
		p(512, 840, 512, 330, 420, 336, 250, 336, 200, 300, 0, 200, 0, 20))
	band := cat(p(1120, 0), downstairs("E"), housePath("E", -70, 168, -60, 100, 0, -100, 0, -260),
		p(792, 0, 792, -345, 700, -345, 700, -20, 0, 20))
	toStreet := func(path []mapkit.V2) []mapkit.V2 {
		// The previous path already ends on the shared aisle.
		out := slices.Clone(path[:len(path)-1])
		slices.Reverse(out)
		return out
	}
	rs := []mapkit.Route{
		r("Elite Comics entrance to Slosh 33", 0, p(-2348, 60, -2348, 232, -2350, 482, -2428, 484)),
		r("Rewind entrance to tape 33", 0, p(-1968, 60, -1968, 296, -1936, 370, -1936, 438)),
		r("Old Ember entrance to smoker", 0, p(-1472, 60, -1472, 255, -1472, 512, -1270, 512, -1270, 649, -1745, 649)),
		r("Taco Tower entrance to intercom", 0, p(-2388, -80, -2388, -479, -2302, -533, -2302, -600)),
		r("Rewind entrance to Slosh reward", 0, p(-1968, 60, -1968, 232, -2035, 300, -2035, 440, -2008, 480, -2008, 620)),
		r("Arcade roof vent -> west stairs", roof, p(-1152, 1150, -1220, 1150, -1220, 1056, -1410, 1056)),
		r("S3 vent -> bridge", roof, p(1152, -1150, 1232, -1150, 1232, -1056, 800, -1056)),
		r("N2 kitchen -> bypass", 0, housePath("N2", 140, 30, 173, -28, 173, -166, 125, -166)),
		r("S2 kitchen -> bypass", 0, housePath("S2", 140, 30, 173, -28, 173, -166, 125, -166)),
		r("N1 desk stash", roof, p(-384, 1056, -320, 1060, -320, 1212)),
		r("S1 desk stash", roof, p(-384, -1056, -448, -1060, -448, -1212)),

		r("water tower hatch -> turret operator station", wtRoofTop, p(1801, 1150, 1804, 1182, 1813, 1233)),
		r("west end of Neiman Road across the former bank", 0, p(-3000, -72, -2660, -72)),
		r("street -> arcade -> BattleAxe stairs -> LAN hall -> Crescent stairs -> band room -> street", 0, arcade, toStreet(band)),
		r("street -> band room -> Crescent stairs -> LAN hall -> reveal stairs -> blue house -> street", 0, band, toStreet(blue)),
		r("street -> blue house -> reveal stairs -> LAN hall -> BattleAxe stairs -> arcade -> street", 0, blue, toStreet(arcade)),
		r("LAN hall centre aisle -> rear pod weapons", hf, p(0, 16, -320, 16, -320, -240, -480, -240, 480, -240)),
		r("south rink entrance -> Egon", 0, p(0, -256, 0, -144, -192, -144)),
		r("arcade spawn -> pink passage", bf, housePath("N0", -144, -128, 0, -150, 0, -260), p(-1152, 448)),
		r("arcade east flank -> pink passage", bf, housePath("N0", -100, 168, -100, 100, 20, 80, 20, -100, 0, -150, 0, -260)),
		r("arcade west flank -> pink passage", bf, housePath("N0", -100, 168, -115, 82, -115, -90, 0, -150, 0, -260)),
		r("arcade approach -> around house corner -> MP5", 0, p(-1320, 764, -1430, 805, -1440, 872)),
		r("blue porch spawn -> street", 0, p(180, 812, 288, 812, 288, 755, 300, 740)),
		r("band spawn -> around sofa -> shotgun", bf, p(1404, -90, 1352, -108, 1352, -196, 1404, -204)),
		r("blue passage spawn -> LAN balcony", -320, p(512, 520, 512, 380, 512, 330)),
		// Two-story houses: up the inside stairs, through the bedroom and out by the bridge door.
		r("N1 ground floor -> stairs up -> bedroom -> east bridge", 0,
			housePath("N1", -20, 40, -218, 100, -218, 168, -30, 168, 0, 100, 0, 0, 300, 0)),
		r("S1 bedroom -> west bridge door -> S0 roof", 144, housePath("S1", 0, 0, 300, 0, 420, 0)),
		// back over the roofs
		r("snowbank -> S0 roof", 0, p(-1800, -1176, -1700, -1176, -1420, -1176, -1300, -1100)),
		r("roof loop: S row -> garages -> east -> N row", 144, p(-1300, -1056, -1152, -1056, 1152, -1056, 1344, -1056, 1344, -900,
			1344, -760, 1344, -600, 1440, -576, 1440, -350, 1440, 0, 1440, 350,
			1440, 576, 1344, 576, 1344, 760, 1344, 900, 1344, 1056, -1152, 1056, -1300, 1056)),
		r("N0 roof -> exterior stairs -> ground", 144, p(-1350, 1180, -1440, 1210, -1440, 1100, -1440, 980, -1440, 900)),
		r("east house exterior stairs up", 0, p(1720, -288, 1690, -288, 1490, -288, 1490, -220)),
		// the band room (east house basement: local x -> world -y, local y -> world x - 1504)
		r("east house door -> the stage front and the PLAY button", -176, p(1288, 0, 1404, 0, 1404, 100, 1494, 100)),
		r("east house door -> the PLAY button on the PA", -176, p(1288, 0, 1324, 0, 1324, 70)),
		r("east house door -> stairs up", -176, p(1288, 0, 1404, 0, 1604, 60, 1672, 70, 1670, 30)),
		r("east house door -> the sofa and the merch table", -176, p(1288, 0, 1404, 0, 1404, -90)),
		// interactive spots (doors/breakables are entities: the space behind them must be open)
		r("hall -> server room", -464, p(-560, -200, -560, -360, -560, -420, -560, -500)),
		r("server room -> HALL EXIT pad", hf, p(-560, -526, -560, -448, -480, -412)),
		r("HALL EXIT arrival -> LAN aisle", hf, p(-560, -264, -560, -240, -650, -240, -650, 16)),
		r("road -> north garage -> breaker 1", 0, p(1200, 576, 1270, 576, 1330, 576, 1540, 580)),
		r("arcade passage -> breaker 2", bf, p(-1152, 120, -1152, -10)),
		r("west street -> Elite Comics -> round the bins -> west rack", 0, p(-2348, 60, -2348, 180, -2348, 240, -2348, 342, -2500, 342)),
		r("west street -> Elite Comics door -> counter", 0, p(-2348, 60, -2348, 252, -2275, 252)),
		r("Elite Comics: between the back-issue tables to the new releases", 0, p(-2348, 60, -2348, 230, -2348, 330, -2350, 400, -2350, 485)),
		r("Elite Comics: door -> side door -> out to the lot", 0, p(-2348, 60, -2348, 230, -2348, 362, -2480, 362, -2575, 362)),
		r("west street -> Taco Tower -> counter", 0, p(-2388, -60, -2388, -300, -2388, -650)),
		r("Taco Tower: door -> side door -> the lane", 0, p(-2388, -300, -2388, -568, -2500, -568, -2578, -568)),
		r("Taco Tower drive-thru: in on the west, round the back, up to the car at the window", 0,
			p(-2620, -100, -2620, -840, -2180, -840, -2180, -660)),
		r("west street -> Old Ember door -> between the tables -> order line", 0, p(-1472, 60, -1472, 250, -1472, 400, -1472, 520)),
		r("Old Ember order line -> counter gap -> kitchen", 2, p(-1472, 520, -1270, 520, -1270, 600, -1270, 660, -1500, 660)),
		r("Old Ember order line -> side door -> loop road", 2, p(-1472, 512, -1300, 512, -1100, 512)),
		r("loop road -> Old Ember side door -> health kit", 0, p(-1100, 512, -1232, 512)),
		r("Old Ember dining: aisle between the tables and the booths", 2, p(-1472, 300, -1670, 300, -1670, 440, -1540, 440, -1472, 440, -1340, 440, -1340, 300, -1472, 300)),
		r("jump plane: aft spawn -> along the cabin -> to the door", 820, p(240, 0, -200, 0, 0, 0, 80, 0, 80, 40)),
		r("west street -> Rewind Video -> round the aisle", 0, p(-1968, 60, -1968, 232, -2035, 300, -2035, 440, -2035, 500)),
		r("Rewind Video: door -> curtain -> back room -> yard door -> the yard", 0, p(-1968, 60, -1968, 232, -2035, 300, -2035, 440, -2008, 480, -2008, 540, -2008, 620, -2008, 740)),
		r("Rewind Video: the east side, past the candy stand and the aisle", 0, p(-1968, 60, -1968, 300, -1940, 360, -1940, 500)),
		r("west street -> breaker 3", 0, p(-2500, 60, -2900, 60, -2915, 200)),
		r("back yard -> steam vent", 0, p(384, -1400, 384, -1316)),
		r("arcade passage -> health charger", bf, p(-1152, 600, -1152, 448, -1184, 448)),
		r("band room passage -> armor charger", bf, p(1200, 0, 1056, 0, 1056, 18)),
		r("hall -> stage -> teleport pad", -464, p(250, -200, 250, -268, 255, -330)),
		r("hall -> centre stage", -464, p(0, -200, 0, -268, 0, -320)),
		r("hall -> stage uranium -> roof pad", hf, p(96, -200, 96, -330, 255, -330)),
	}
	// Cross each former stair opening and its railing line, from the kitchen and back.
	for _, h := range layout.Houses {
		if !h.HasBasement() {
			rs = append(rs, r(h.Name+" ground floor -> across former stairwell -> kitchen", 0,
				housePath(h.Name, 0, 95, 0, 168, 176, 168, 176, 95)))
		}
	}
	rs = append(rs, rooftopLandingRoutes()...)
	rs = append(rs, rinkBenchRoutes()...)
	rs = append(rs, rinkHoleRoutes()...)
	rs = append(rs, lanDropRoutes()...)
	for _, h := range layout.Houses {
		rs = append(rs, r(h.Name+" kitchen appliance", 0, housePath(h.Name, 140, 30, 174, -30, 174, -173)))
	}
	for _, s := range laboratories {
		y := labY - s.side*112
		rs = append(rs, r(s.id+" kitchen -> film", 0, housePath(s.id, 140, 30, 160, 160)),
			r(s.id+" photo exit", labZ, p(labX-144, y, labX+128, y)),
			r(s.id+" opposite exit", labZ, p(labX-144, y, labX-144, labY, labX-144, labY+s.side*112, labX+128, labY+s.side*112)),
			r(s.id+" rear yard", 0, p(-384, s.side*1360, -280, s.side*1360)))
	}
	return rs
}
