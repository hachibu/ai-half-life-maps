package main

import "halflifemaps/tools/mapkit"

// routes are the walks that must stay passable (make test MAP=justincon_2026 walks them).
func routes() []mapkit.Route {
	n := func(cx, x, y float64) mapkit.V2 { return mapkit.V2{cx + x, 1056 + y} }  // north-row house: local -> world
	s := func(cx, x, y float64) mapkit.V2 { return mapkit.V2{cx - x, -1056 - y} } // south-row house: local -> world
	type conv func(cx, x, y float64) mapkit.V2
	houseDown := func(c conv, cx float64) []mapkit.V2 {
		return []mapkit.V2{c(cx, -20, -170), c(cx, -20, 40), c(cx, 120, 60), c(cx, 222, 90), c(cx, 222, 168)} // round the railing, past the fridge
	}
	basementOut := func(c conv, cx float64) []mapkit.V2 {
		return []mapkit.V2{c(cx, -100, 168), c(cx, -100, -100), c(cx, 0, -150), c(cx, 0, -260)}
	}
	cat := func(parts ...[]mapkit.V2) []mapkit.V2 {
		var out []mapkit.V2
		for _, p := range parts {
			out = append(out, p...)
		}
		return out
	}
	const cxN, cxS = -384.0, -384.0
	const cb = 384.0 // the blue house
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
	return []mapkit.Route{
		// in through one house, under the street, up through another
		r("street -> N1 house -> stairs down", 0, p(-300, 760), []mapkit.V2{n(cxN, 0, -240)}, houseDown(n, cxN)),
		r("N1 basement -> ring tunnel -> S1 basement", -176, basementOut(n, cxN), p(cxN, 576, -1024, 576, -1024, -576, cxS, -576),
			[]mapkit.V2{s(cxS, 0, -260), s(cxS, 0, -150), s(cxS, -100, -100), s(cxS, -100, 168)}),
		r("S1 basement -> stairs up -> street", -176, []mapkit.V2{
			s(cxS, -80, 168), s(cxS, 222, 168), s(cxS, 222, 90), s(cxS, 120, 60), s(cxS, -20, 40),
			s(cxS, -20, -170), s(cxS, 0, -240),
		}, p(-300, -760)),
		// two-story houses: up the inside stairs, through the bedroom and out by the bridge door
		r("N1 ground floor -> stairs up -> bedroom -> east bridge", 0, []mapkit.V2{
			n(cxN, -20, 40), n(cxN, -218, 100), n(cxN, -218, 168), n(cxN, -30, 168), n(cxN, 0, 100), n(cxN, 0, 0), n(cxN, 300, 0),
		}),
		r("S1 bedroom -> west bridge door -> S0 roof", 144, []mapkit.V2{s(cxS, 0, 0), s(cxS, 300, 0), s(cxS, 420, 0)}),
		r("corner house N0 -> ring tunnel", -176, basementOut(n, -1152), p(-1152, 576, -1024, 576)),
		r("corner house S3 -> ring tunnel", -176, basementOut(s, 1152), p(1152, -576, 1024, -576)),
		// back over the roofs
		r("snowbank -> S0 roof", 0, p(-1800, -1176, -1700, -1176, -1420, -1176, -1300, -1100)),
		r("roof loop: S row -> garages -> east -> N row", 144, p(-1300, -1056, -1152, -1056, 1152, -1056, 1344, -1056, 1344, -900,
			1344, -760, 1344, -600, 1440, -576, 1440, -350, 1440, 0, 1440, 350,
			1440, 576, 1344, 576, 1344, 760, 1344, 900, 1344, 1056, -1152, 1056, -1300, 1056)),
		r("N0 roof -> exterior stairs -> ground", 144, p(-1350, 1180, -1440, 1210, -1440, 1100, -1440, 980, -1440, 900)),
		r("east house exterior stairs up", 0, p(1720, -288, 1690, -288, 1490, -288, 1490, -220)),
		// the blue house reveal and the hall
		r("street -> blue house -> computer room", 0, p(300, 740), []mapkit.V2{n(cb, 0, -240)}, houseDown(n, cb),
			[]mapkit.V2{n(cb, -100, 168), n(cb, -100, 0)}),
		r("computer room -> reveal stairs -> balcony", -176, []mapkit.V2{n(cb, -100, 0), n(cb, 128, -150)},
			p(512, 840, 512, 700, 512, 500, 512, 330)),
		r("balcony -> stairs -> hall floor", -320, p(512, 330, 420, 336, 250, 336, 200, 300, 0, 200)),
		r("hall -> BattleAxe stairs -> ring tunnel", -464, p(0, 20, -700, 20, -700, 345, -792, 345, -792, 60, -792, 0, -900, 0, -1024, 0)),
		r("hall -> Crescent stairs -> ring tunnel", -464, p(0, 20, 700, -20, 700, -345, 792, -345, 792, -60, 792, 0, 900, 0, 1024, 0)),
		r("ring tunnel -> east house basement", -176, p(1024, 0, 1150, 0, 1270, 0, 1340, 0)),
		// the band room (east house basement: local x -> world -y, local y -> world x - 1504)
		r("east house door -> the stage front and the PLAY button", -176, p(1288, 0, 1404, 0, 1404, 100, 1494, 100)),
		r("east house door -> the PLAY button on the PA", -176, p(1288, 0, 1324, 0, 1324, 70)),
		r("east house door -> stairs up", -176, p(1288, 0, 1404, 0, 1604, 60, 1672, 70, 1670, 30)),
		r("east house door -> the sofa and the merch table", -176, p(1288, 0, 1404, 0, 1404, -90)),
		// interactive spots (doors/breakables are entities: the space behind them must be open)
		r("hall -> server room", -464, p(-560, -200, -560, -360, -560, -420, -560, -500)),
		r("road -> north garage -> breaker 1", 0, p(1200, 576, 1270, 576, 1330, 576, 1540, 580)),
		r("south tunnel -> breaker 2", -176, p(-300, -576, 0, -576, 0, -610)),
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
		r("Old Ember dining: aisle between the tables and the booths", 2, p(-1472, 300, -1670, 300, -1670, 440, -1540, 440, -1472, 440, -1340, 440, -1340, 300, -1472, 300)),
		r("jump plane: aft spawn -> along the cabin -> to the door", 820, p(240, 0, -200, 0, 0, 0, 80, 0, 80, 40)),
		r("west street -> Rewind Video -> round the aisle", 0, p(-1968, 60, -1968, 232, -2035, 300, -2035, 440, -2035, 500)),
		r("Rewind Video: door -> curtain -> back room -> yard door -> the yard", 0, p(-1968, 60, -1968, 232, -2035, 300, -2035, 440, -2008, 480, -2008, 540, -2008, 620, -2008, 740)),
		r("Rewind Video: the east side, past the candy stand and the aisle", 0, p(-1968, 60, -1968, 300, -1940, 360, -1940, 500)),
		r("west street -> breaker 3", 0, p(-2500, 60, -2900, 60, -2915, 200)),
		r("back yard -> steam vent", 0, p(384, -1400, 384, -1316)),
		r("tunnel -> health charger", -176, p(-1024, -200, -1040, -396)),
		r("tunnel -> armor charger", -176, p(1024, -200, 1040, -396)),
		r("hall -> stage -> teleport pad", -464, p(250, -200, 250, -268, 255, -330)),
		r("hall -> centre stage", -464, p(0, -200, 0, -268, 0, -320)),
	}
}
