package day06

import (
	"slices"
)

type Light struct {
	id          int
	connections []*Light
}

func (light *Light) ConnectTo(other *Light) {
	if !slices.Contains(light.connections, other) {
		light.connections = append(light.connections, other)
		other.connections = append(other.connections, light)
	}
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
