package main

import (
	"encoding/json"
	"fmt"
	"os"

	"halflifemaps/tools/bspfile"
)

// view is one preview shot from VIEWS.json: [name, [x, y, z] eye, [x, y, z] target].
type view struct {
	Name        string
	Eye, Target [3]float64
}

func (v *view) UnmarshalJSON(b []byte) error {
	var raw []json.RawMessage
	if err := json.Unmarshal(b, &raw); err != nil {
		return err
	}
	if len(raw) != 3 {
		return fmt.Errorf("view %s: want [name, eye, target]", string(b)) //nolint:err113 // input error, shown as is
	}
	if err := json.Unmarshal(raw[0], &v.Name); err != nil {
		return err
	}
	if err := json.Unmarshal(raw[1], &v.Eye); err != nil {
		return err
	}
	return json.Unmarshal(raw[2], &v.Target)
}

// cameraClearance is how far around a preview camera must be open space: the renderer clips at one unit in front
// of the eye, so a camera this close to a wall still shows the room.
const cameraClearance = 2.0

// views checks that every preview camera stands in open space. A camera inside solid (or outside the world) sees
// the backs of faces, which the renderer culls, so its screenshot is partly or wholly black; CI's blank-image
// check only catches a frame that is entirely one colour.
func views(m *bspfile.BSP, path string) bool {
	data, err := os.ReadFile(path)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	var vs []view
	if err := json.Unmarshal(data, &vs); err != nil {
		fmt.Fprintln(os.Stderr, "bad views file:", err)
		os.Exit(2)
	}
	bad := 0
	for _, v := range vs {
		res := "OK"
		switch {
		case v.Eye == v.Target:
			res = "FAIL camera and target are the same point"
		case cameraBlocked(m, v.Eye):
			res = fmt.Sprintf("FAIL camera %v is inside solid or outside the world (or within %g units of it)", v.Eye, cameraClearance)
		}
		if res != "OK" {
			bad++
		}
		fmt.Printf("%-20s %s\n", v.Name, res)
	}
	fmt.Printf("views: %d  bad cameras: %d\n", len(vs), bad)
	return bad > 0
}

// cameraBlocked is whether p, or a point cameraClearance away from it along an axis, is solid.
func cameraBlocked(m *bspfile.BSP, p [3]float64) bool {
	if m.Solid(p) {
		return true
	}
	for k := range 3 {
		for _, d := range []float64{-cameraClearance, cameraClearance} {
			q := p
			q[k] += d
			if m.Solid(q) {
				return true
			}
		}
	}
	return false
}
