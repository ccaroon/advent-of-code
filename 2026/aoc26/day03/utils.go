package day03

import "math"

func Distance(pos1, pos2 Position) float64 {
	var distance float64

	// y = row
	// x = col
	// sqrt((x2 - x1)^2 + (y2 - y1)^2)

	hGap := math.Pow(float64(pos2.col)-float64(pos1.col), 2)
	vGap := math.Pow(float64(pos2.row)-float64(pos1.row), 2)

	tGap := hGap + vGap
	distance = math.Sqrt(tGap)

	return distance
}
