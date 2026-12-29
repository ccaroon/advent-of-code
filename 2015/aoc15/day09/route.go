package day09

// An ordered path between multiple locations
type Route struct {
	locations []*Location
}

func NewRoute(locations []*Location) *Route {
	return &Route{
		locations: locations,
	}
}

func (rte *Route) Length() int {
	var totalDistance int

	for idx, loc := range rte.locations {
		dLocIdx := idx + 1
		if dLocIdx < len(rte.locations) {
			destLoc := rte.locations[dLocIdx]
			totalDistance += loc.DistanceTo(destLoc)
		}
	}

	return totalDistance
}
