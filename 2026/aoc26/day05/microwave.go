package day05

import (
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"

	"github.com/mowshon/iterium/v2"
)

// all single button presses

// all two button combos

// find ALL 3 button combination of the input
// execute all button presses
// find all distinct results
// add them up

type Button struct {
	id     string
	Action func(displayValue string) string
}

type Microwave struct {
	buttons      map[string]*Button
	DisplayValue string
}

func NewButton(btnId string) *Button {
	var button Button = Button{
		id: btnId,
	}

	switch {
	case btnId == "oct":
		button.Action = func(dv string) string {
			value, _ := strconv.Atoi(dv)
			return fmt.Sprintf("%o", value)
		}
	case btnId == "bksp":
		button.Action = func(dv string) string {
			dvLen := len(dv)
			if dvLen == 1 {
				return "0"
			} else {
				return dv[0 : dvLen-1]
			}
		}
	case strings.HasPrefix(btnId, "*"):
		button.Action = func(dv string) string {
			value, _ := strconv.Atoi(dv)
			mult, _ := strconv.Atoi(button.id[1:])

			return fmt.Sprintf("%d", value*mult)
		}
	case strings.HasPrefix(btnId, "/"):
		button.Action = func(dv string) string {
			value, _ := strconv.Atoi(dv)
			div, _ := strconv.Atoi(button.id[1:])

			return fmt.Sprintf("%d", int(value/div))
		}
	case strings.Contains(btnId, "->"):
		button.Action = func(dv string) string {
			find, replace, _ := strings.Cut(button.id, "->")

			return strings.ReplaceAll(dv, find, replace)
		}
	default:
		// single digit. Ex: '9'
		button.Action = func(dv string) string {
			if dv == "0" {
				return button.id
			} else {
				return dv + button.id
			}
		}
	}

	return &button
}

func NewMicrowave(buttonDesc []string) *Microwave {
	var microwave Microwave = Microwave{
		DisplayValue: "0",
	}

	microwave.buttons = make(map[string]*Button, len(buttonDesc))

	for _, btnId := range buttonDesc {
		newBtn := NewButton(btnId)
		microwave.buttons[btnId] = newBtn
	}

	return &microwave
}

func (mw *Microwave) Clear() {
	mw.DisplayValue = "0"
}

func (mw *Microwave) PressButton(btnId string) {
	button := mw.buttons[btnId]

	// oldDV := mw.DisplayValue
	newDV := button.Action(mw.DisplayValue)
	if len(newDV) <= 4 {
		mw.DisplayValue = newDV
	}
}

func (mw *Microwave) StressTest(count int) []string {
	var uniqueDV map[string]bool = make(map[string]bool)

	allButtons := slices.Collect(maps.Keys(mw.buttons))
	pCount := iterium.ProductCount(len(allButtons), count)
	fmt.Printf("ProductCount(%d): %d\n", count, pCount)
	for set := range iterium.Product(allButtons, count) {
		// fmt.Printf("%v (%d) [%T]\n", set, len(set), set)
		mw.Clear()
		for idx := range len(set) {
			mw.PressButton(set[idx])
		}
		uniqueDV[mw.DisplayValue] = true
	}

	return slices.Collect(maps.Keys(uniqueDV))
}
