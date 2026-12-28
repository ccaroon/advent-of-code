package day06

import (
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
)

type Coord struct {
	row int
	col int
}

type LightSet struct {
	lights []*Light
}

var (
	// LIVE
	L1C = Coord{47, 30}
	L2C = Coord{29, 59}
	L3C = Coord{56, 35}

	// TEST
	L1CT = Coord{11, 20}
	L2CT = Coord{10, 22}
	L3CT = Coord{12, 20}
)

func (ls *LightSet) MakeConnections(instruction string) {
	// parse instructions
	// 5-7,6,2
	mainId, otherIds, _ := strings.Cut(instruction, "-")
	// fmt.Printf("MC: [%s]->[%s]\n", mainId, otherIds)

	// Find/Create Main Light
	mlId, _ := strconv.Atoi(mainId)
	mainLight := ls.GetLight(mlId)

	// Find/Create each Other Light and connect to Main Light
	for _, id := range strings.Split(otherIds, ",") {
		olId, _ := strconv.Atoi(id)
		otherLight := ls.GetLight(olId)
		mainLight.Connect(otherLight)
	}
}

func (ls *LightSet) FindCenter() *Light {
	var foundLights []*Light

	for len(ls.lights) > 1 {
		// Collect Corners & Edges
		for _, light := range ls.lights {
			if light.isCorner() || light.isEdge() {
				foundLights = append(foundLights, light)
			}
		}

		// Disconnect all found lights and remove from set
		for _, light := range foundLights {
			// Disconnect each from all other lights
			light.DisconnectAll()

			// remove each from the LightSet
			idx := slices.Index(ls.lights, light)
			ls.lights = slices.Delete(ls.lights, idx, idx+1)
		}

		// reset to find more corners & edges
		foundLights = make([]*Light, 0)
	}

	return ls.lights[0]
}

func (ls *LightSet) SetOrientation() {
	for idx := range 3 {
		light := ls.GetLight(idx + 1)
		fmt.Printf("%s\n", light)
	}
}

func (ls *LightSet) FindCoord(light *Light) Coord {
	return Coord{12, 22}
}

// func (ls *LightSet) FindCorner() *Light {
// 	var cornerLight *Light

// 	for _, light := range ls.lights {
// 		if light.isCorner() {
// 			cornerLight = light
// 			break
// 		}
// 	}

// 	return cornerLight
// }

// Find an Corner and walk the Edge for `steps` amount of moves
// always making sure to stay on the edge
// Return the Light you stop on
// func (ls *LightSet) WalkEdge(startLight *Light, steps int) *Light {
// 	var currLight *Light = startLight
// 	var prevLight *Light

// 	for _ = range steps {
// 		for _, light := range currLight.connections {
// 			if light.isEdge() && light != prevLight {
// 				prevLight = currLight
// 				currLight = light
// 				break
// 			}
// 		}
// 	}

// 	return currLight
// }

func (ls *LightSet) GetLight(id int) *Light {
	var light *Light

	idx := slices.IndexFunc(ls.lights, func(l *Light) bool {
		return l.id == id
	})

	if idx != -1 {
		light = ls.lights[idx]
	} else {
		light = &Light{id: id}
		ls.lights = append(ls.lights, light)
	}

	return light
}

func (ls *LightSet) CenterIndex() int {
	numLights := len(ls.lights)
	idx := (math.Sqrt(float64(numLights)) - 1) / 2.0

	return int(idx)
}

func (ls *LightSet) Count() int {
	return len(ls.lights)
}
