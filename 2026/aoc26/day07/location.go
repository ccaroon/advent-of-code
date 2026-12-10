package day07

type Location struct {
	x int
	y int
}

func (loc *Location) MidPointTo(other *Location) Location {
	var midPoint Location

	// X
	xLow := min(loc.x, other.x)
	xHigh := max(loc.x, other.x)
	xDiff := (xHigh - xLow) / 2
	midPoint.x = xLow + xDiff

	// X
	yLow := min(loc.y, other.y)
	yHigh := max(loc.y, other.y)
	yDiff := (yHigh - yLow) / 2
	midPoint.y = yLow + yDiff

	return midPoint
}
