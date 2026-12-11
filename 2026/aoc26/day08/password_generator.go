package day08

import (
	"fmt"
	"slices"
)

type PGParams struct {
	seed   string
	start  int
	length int
}

// On each step N (starting with N=1), find the N letters that start from the
// Nth letter in the string, and copy those letters in the reverse order to the
// end of the string. So, step 1 would use just the first letter of the string,
// step 2 would use the 2 letters starting with the 2nd letter in the string,
// step 3 would use the 3 letters starting with the 3rd letter in the string,
// and so on.

func GeneratePassword(params *PGParams) string {
	var passwordSource string = params.seed
	var requiredLen int = params.start + params.length + 1
	var n int = 1

	for len(passwordSource) < requiredLen {
		newLetters := passwordSource[n-1 : n+n-1]
		asRunes := []rune(newLetters)

		slices.Reverse(asRunes)
		passwordSource += string(asRunes)

		n += 1
	}

	fmt.Println(passwordSource)

	password := passwordSource[params.start-1 : params.start-1+params.length]

	return password
}

// abcde
// a
// cb
// edc
// caed
// ebcae
// cdebca
// accdebc
// deaccdeb
// bedeaccde
// acbedeaccd
// ceacbedeacc
func GeneratePassword2(params *PGParams) string {
	// var passwordSource string = params.seed
	// var requiredLen int = params.start + params.length + 1
	// var n int = 1

	// Figure out a patter?
	// or algorithm to compute the password "directly"
	// or

	return ""
}
