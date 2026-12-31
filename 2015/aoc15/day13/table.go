package day13

const (
	Left = iota
	Right
)

type Seat struct {
	occupant *Person
	left     *Person
	right    *Person
}

type Table struct {
	seats []*Seat
}

func (seat *Seat) Happiness() int {
	var happiness int

	happiness += seat.occupant.GetRule(seat.left.Name).delta
	happiness += seat.occupant.GetRule(seat.right.Name).delta

	return happiness
}

func (table *Table) SeatGuests(guests []*Person) {
	var numGuests int = len(guests)
	table.seats = make([]*Seat, numGuests, numGuests)

	// First Seat
	table.seats[0] = &Seat{
		occupant: guests[0],
		left:     guests[numGuests-1],
		right:    guests[1],
	}

	// Last Seat
	table.seats[numGuests-1] = &Seat{
		occupant: guests[numGuests-1],
		left:     guests[numGuests-2],
		right:    guests[0],
	}

	for seatNum := 1; seatNum < numGuests-1; seatNum += 1 {
		person := guests[seatNum]
		// fmt.Printf("%d - %s\n", seatNum, person.Name)
		table.seats[seatNum] = &Seat{
			occupant: person,
			left:     guests[seatNum-1],
			right:    guests[seatNum+1],
		}
	}
}

func (table *Table) Happiness() int {
	var happyDelta int

	for _, seat := range table.seats {
		happyDelta += seat.Happiness()
	}

	return happyDelta
}
