package day06

func (day *Day06) SolvePart1() error {
	var lightSet LightSet = LightSet{}

	// Read instructions; make connections
	for _, inst := range day.Input {
		lightSet.MakeConnections(inst)
	}

	cLight := lightSet.FindCenter()
	day.Answer = cLight.id

	return nil
}

func (day *Day06) SolvePart2() error {
	var lightSet LightSet = LightSet{}

	// Read instructions; make connections
	for _, inst := range day.Input {
		lightSet.MakeConnections(inst)
	}

	var preSetCoords []Coord = []Coord{
		L1C, L2C, L3C,
	}
	// var preSetCoords []Coord = []Coord{
	// 	L1CT, L2CT, L3CT,
	// }

	for idx := range len(preSetCoords) {
		light := lightSet.GetLight(idx + 1)
		light.coord = &preSetCoords[idx]
	}

	lightSet.SetOrientation()

	// TODO: stub
	// answerStr := fmt.Sprintf("%d0%d", coord.row, coord.col)

	day.Answer = 0

	return nil
}
