package iteration

import "strings"

// Repeat takes a character and an integer
// and returns a string of the character repeated specified number of times
func Repeat(character string, repeat int) string {
	if repeat <= 0 {
		return character
	}

	var repeated strings.Builder
	for range repeat {
		repeated.WriteString(character)
	}

	return repeated.String()
}
