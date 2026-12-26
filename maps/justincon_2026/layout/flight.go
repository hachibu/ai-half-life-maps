package layout

import "math"

// FlightNodes and the following dimensions define the shared aircraft path for the server and walkthrough.
const (
	FlightNodes     = 24
	FlightLookahead = 80 // How far ahead the train looks to get its heading.
	FlightAltitude  = 872.0
	FlightSpeed     = 140.0
	FlightOffset    = 480.0 // Distance from the center of the park to either flyby.
)

// FlightTrackPoint gives the position of a path_track or a walkthrough key. The train runs level and straight through each station. Both fixed arrival spots stay over
// the center aisle throughout the open window, including the train's forward look-ahead.
func FlightTrackPoint(k int) (x, y float64) {
	a := -math.Pi/2 + 2*math.Pi*float64(k)/FlightNodes
	x, y = 800*math.Cos(a), FlightOffset*math.Sin(a)
	if k <= 2 || k >= 22 {
		y = -FlightOffset
	}
	if k >= 10 && k <= 14 {
		y = FlightOffset
	}
	return math.Round(x), math.Round(y)
}
