package day06

import (
	"fmt"
	"slices"
	"strings"
)

type Light struct {
	id          int
	coord       *Coord
	connections []*Light
}

func (light *Light) Connect(other *Light) {
	if !slices.Contains(light.connections, other) {
		light.connections = append(light.connections, other)

	}

	if !slices.Contains(other.connections, light) {
		other.connections = append(other.connections, light)
	}
}

func (light *Light) Disconnect(other *Light) {
	var idx int

	// Disconnect light -> other
	idx = slices.Index(light.connections, other)
	if idx != -1 {
		light.connections = slices.Delete(light.connections, idx, idx+1)
	}

	// Disconnect other -> light
	idx = slices.Index(other.connections, light)
	if idx != -1 {
		other.connections = slices.Delete(other.connections, idx, idx+1)
	}
}

func (light *Light) DisconnectAll() {
	// Create a clone of the light's connections
	// b/c Disconnect() modifies light.connections
	// and we don't want it changing under us
	conns := slices.Clone(light.connections)
	for _, other := range conns {
		light.Disconnect(other)
	}
}

func (light *Light) IsConnectedTo(other *Light) bool {
	return slices.Contains(light.connections, other)
}

func (light *Light) isCorner() bool {
	return len(light.connections) == 2
}

func (light *Light) isEdge() bool {
	return len(light.connections) == 3
}

func (light *Light) isInterior() bool {
	return len(light.connections) == 4
}

func (light *Light) Type() string {
	var lType string = "unknown"

	if light.isCorner() {
		lType = "corner"
	} else if light.isEdge() {
		lType = "edge"
	} else if light.isInterior() {
		lType = "interior"
	}

	return lType
}

func (light *Light) UpdateCoords() {
	if light.coord == nil {
		panic(fmt.Sprintf("L#%04d coords unknown"))
	}
}

func (light *Light) String() string {
	var output string

	output = fmt.Sprintf("#%03d (%v) <%s>: [", light.id, light.coord, light.Type())

	// connect.ids
	for _, other := range light.connections {
		output += fmt.Sprintf("%d ", other.id)
	}
	output = strings.TrimSpace(output) + "]"

	return output
}
