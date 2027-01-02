package iteration

import "strings"

// Repeat takes a character and an integer
// and returns a string of the character repeated specified number of times
func Repeat(character string, repeat int) string {
	var repeated strings.Builder
	for i := 0; i < repeat; i++ {
		repeated.WriteString(character)
	}

	return repeated.String()
}
