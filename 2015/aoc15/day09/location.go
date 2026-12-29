package day09

import (
	"fmt"
	"slices"
)

type Location struct {
	Name         string
	Destinations []Destination
}

type Destination struct {
	Loc      *Location
	Distance int
}

func NewLocation(name string) *Location {
	return &Location{
		Name: name,
	}
}

func (loc *Location) addDestination(dstLoc *Location, distance int) {
	dest := Destination{
		Loc:      dstLoc,
		Distance: distance,
	}

	loc.Destinations = append(loc.Destinations, dest)
}

func (loc *Location) DistanceTo(other *Location) int {
	idx := slices.IndexFunc(loc.Destinations, func(dest Destination) bool {
		return dest.Loc.Name == other.Name
	})

	dest := loc.Destinations[idx]
	return dest.Distance
}

func (loc *Location) Print() {
	fmt.Println(loc.Name)
	for _, dest := range loc.Destinations {
		fmt.Printf("  -> %s %d miles\n", dest.Loc.Name, dest.Distance)
	}
}
