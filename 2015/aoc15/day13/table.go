package day13

const (
	Left = iota
	Right
)

type Seat struct {
	occupant  *Person
	left      *Person
	right     *Person
	happiness int
}

type Table struct {
	seats []*Seat
}

func (seat *Seat) Happiness() int {
	var happiness int

	// happiness += left.

	return happiness
}

// Seat a person at the table in the first open seat
func (table *Table) Seat(person *Person) {

}

// Seat a person at the Table next to a specific other person
func (table *Table) SeatNextTo(person *Person, other *Person, position int) {
	seat := table.findPerson(other)

	// TODO: this will potentially UNSEAT someone else
	// ...must keep track of that
	switch position {
	case Left:
		seat.left = person
	case Right:
		seat.right = person
	default:
		panic("Position MUST be Left | Right")
	}
}

func (table *Table) findPerson(person *Person) *Seat {
	var foundSeat *Seat

	for _, seat := range table.seats {
		if seat.occupant.Name == person.Name {
			foundSeat = seat
			break
		}
	}

	return foundSeat
}
