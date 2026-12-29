package day09

import (
	"math"
)

func (day *Day09) SolvePart1() error {
	deliveryMap := NewMap()

	for _, input := range day.Input {
		deliveryMap.update(input)
	}

	// for _, loc := range deliveryMap.locations {
	// 	loc.Print()
	// }
	// fmt.Println("--------------------------------")

	shortestRoute := math.MaxInt64
	routes := deliveryMap.findRoutes()
	for _, rte := range routes {
		shortestRoute = min(rte.Length(), shortestRoute)
	}

	day.Answer = shortestRoute

	return nil
}

func (day *Day09) SolvePart2() error {
	deliveryMap := NewMap()

	for _, input := range day.Input {
		deliveryMap.update(input)
	}

	longestRoute := math.MinInt64
	routes := deliveryMap.findRoutes()
	for _, rte := range routes {
		longestRoute = max(rte.Length(), longestRoute)
	}

	day.Answer = longestRoute

	return nil
}
