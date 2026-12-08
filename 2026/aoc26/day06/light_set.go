package day06

import (
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
)

type LightSet struct {
	lights []*Light
}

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
		mainLight.ConnectTo(otherLight)
	}
}

// Find a Corner
// Walk the Edge,
// ...or until half-way => (sqrt(lights)-1) / 2
// "Turn" and walk the Interior until half-way => (sqrt(lights)-1) / 2
// Get ID == Center?
func (ls *LightSet) FindCenter() int {
	var centerLightId int

	return centerLightId
}

func (ls *LightSet) FindCorner() *Light {
	var cornerLight *Light

	for _, light := range ls.lights {
		if light.isCorner() {
			cornerLight = light
			break
		}
	}

	return cornerLight
}

// Find an Corner and walk the Edge for `steps` amount of moves
// always making sure to stay on the edge
// Return the Light you stop on
func (ls *LightSet) WalkEdge(startLight *Light, steps int) *Light {
	var currLight *Light = startLight
	var prevLight *Light

	for _ = range steps {
		for _, light := range currLight.connections {
			if light.isEdge() && light != prevLight {
				prevLight = currLight
				currLight = light
				break
			}
		}
	}

	return currLight
}

func (ls *LightSet) WalkInterior(startLight *Light, steps int) *Light {
	return nil
}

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

func (ls *LightSet) CountConnections() {
	for idx, light := range ls.lights {
		fmt.Printf("%d) #%d => [%d]\n", idx, light.id, len(light.connections))
	}
}
