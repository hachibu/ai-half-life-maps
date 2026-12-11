package main

import (
	"fmt"

	"halflifemaps/tools/mapkit"
)

// routes are the walks that must stay passable (make test MAP=battleaxecombatleague walks them).
func routes() []mapkit.Route {
	p := func(v ...float64) []mapkit.V2 {
		out := make([]mapkit.V2, 0, len(v)/2)
		for i := 0; i+1 < len(v); i += 2 {
			out = append(out, mapkit.V2{v[i], v[i+1]})
		}
		return out
	}
	rs := []mapkit.Route{
		{Name: "red walkout: locker room -> cage", FloorZ: 24, Points: p(0, -1840, 0, -1716, 0, -1300, 0, -400, 0, -300, 0, 0)},
		{Name: "blue walkout: locker room -> cage", FloorZ: 0, Points: p(0, 1580, 0, 1476, 0, 900, 0, 400, 0, 300, 0, 0)},
		{Name: "floor -> lower aisle -> concourse", FloorZ: 0, Points: []mapkit.V2{onoct(820, 0, 0.5), onoct(1900, 0, 0.5)}},
		{Name: "red bays: west end bay -> aisle -> walkout door", FloorZ: 24, Points: p(-264, -1950, -264, -1820, 0, -1820, 0, -1650)},
		{Name: "red bays: middle bay -> aisle", FloorZ: 24, Points: p(50, -1950, 50, -1820)},
		{Name: "blue bays: east end bay -> aisle -> walkout tunnel", FloorZ: 0, Points: p(216, 1690, 216, 1600, 0, 1560, 0, 1300)},
		{Name: "blue bays: middle bay -> aisle", FloorZ: 0, Points: p(-42, 1690, -42, 1560)},
		{Name: "red side doors: locker room -> stage (west)", FloorZ: 24, Points: p(-150, -1850, -232, -1760, -232, -1650, -400, -1500)},
		{Name: "red side doors: locker room -> stage (east)", FloorZ: 24, Points: p(150, -1850, 232, -1760, 232, -1650, 400, -1500)},
		{Name: "blue side tunnels: locker room -> floor (west)", FloorZ: 0, Points: p(-120, 1600, -200, 1500, -200, 900, -200, 700)},
		{Name: "blue side tunnels: locker room -> floor (east)", FloorZ: 0, Points: p(120, 1600, 200, 1500, 200, 900, 200, 700)},
	}
	for _, seg := range []int{1, 3, 5, 7} {
		rs = append(rs, mapkit.Route{
			Name: fmt.Sprintf("concourse stairs -> balcony (corner %d)", seg), FloorZ: 368,
			Points: []mapkit.V2{onoct(1900, seg, 0.05), onoct(2008, seg, 0.06), onoct(2008, seg, 0.34), onoct(2040, seg, 0.34)},
		})
	}
	for _, seg := range []int{0, 1, 2, 3, 4, 5, 7} {
		rs = append(rs, mapkit.Route{
			Name: fmt.Sprintf("balcony -> upper deck top row (side %d)", seg), FloorZ: 608,
			Points: []mapkit.V2{onoct(2030, seg, 0.5), onoct(2620, seg, 0.5)},
		})
	}
	return rs
}

// views are the preview shots (name, eye, target); make views MAP=battleaxecombatleague renders them.
func views() []mapkit.View {
	v := func(name string, ex, ey, ez, tx, ty, tz float64) mapkit.View {
		return mapkit.View{Name: name, Eye: mapkit.V3{ex, ey, ez}, Target: mapkit.V3{tx, ty, tz}}
	}
	return []mapkit.View{
		v("cage", 420, -330, 120, 0, 0, 60), v("stadium", 0, -820, 140, 0, 900, 420),
		v("upperdeck", 1500, 1500, 820, -200, -200, 100), v("walkout", 0, -1150, 80, 0, -1716, 200),
		v("redroom", 50, -1950, 80, 0, -1732, 180),     // from a spawn bay: the corner sign over the walkout door
		v("redBays", -300, -1760, 110, 200, -1980, 60), // the six locker bays from the aisle
		v("blueBays", 240, 1500, 110, -200, 1720, 50),  //
		v("bluetunnel", 0, 800, 60, 0, 1700, 60),
		v("blueroom", 42, 1690, 60, 0, 1476, 170), // from a spawn bay: the corner sign over the tunnel mouth
		stairsView(),
		v("jumbotron", 500, -500, 200, 0, 0, 760), v("walkway", 0, -760, 70, 0, -300, 0),
		v("aisleSteps", 720, -60, 44, 900, 0, 30), v("balconyStairs", 1890, 830, 440, 1632, 1208, 560), // 8-unit stairs
		// interactive: the walkout buttons, the cage-lock button, a cage gate (resting open) and the blue pyro
		v("redButton", -40, -1880, 90, 104, -1732, 76), v("blueButton", 60, 1640, 70, -104, 1476, 52),
		v("arenaFloor", 560, -160, 64, 300, 120, 0), // eye height: the floor around the cage, the cage apron and padding
		v("lockButton", 250, 250, 90, 330, 330, 30),
		v("redSideDoors", 0, -1250, 110, 0, -1716, 90),    // the LED wall from the stage: walkout door and both side doors
		v("blueSideTunnels", 0, 520, 90, 0, 900, 60),      // the three tunnel mouths from the arena floor
		v("blueSideTunnel", 200, 1600, 64, 200, 1000, 60), // down the east side tunnel from the locker room
		v("gateButton", 40, -420, 100, 108, -322, 70),     // the LOCK CAGE pedestal beside the red-side gate v("cageGate", 110, 410, 120, 0, 296, 70),
	}
}

// stairsView looks down the concourse stairs in corner 1 from the balcony at eye height (balconyStairs looks up
// them). It's computed from the octagon so it stays on the stairs if the stadium changes: a hand-typed camera
// ended up inside the stadium wall.
func stairsView() mapkit.View {
	eye, tg := onoct(2010, 1, 0.36), onoct(2008, 1, 0.1)
	return mapkit.View{
		Name: "stairs", Eye: mapkit.V3{mapkit.Round(eye[0]), mapkit.Round(eye[1]), balZ + 64},
		Target: mapkit.V3{mapkit.Round(tg[0]), mapkit.Round(tg[1]), concZ + 20},
	}
}
