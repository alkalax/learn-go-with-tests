package iteration

import (
	"fmt"
	"testing"
)

func TestRepeat(t *testing.T) {
	t.Run("repeat 'a' 5 times", func(t *testing.T) {
		repeated := Repeat("a", 5)
		expected := "aaaaa"
		assertCorrectMessage(t, repeated, expected)
	})

	t.Run("repeat 'b' 7 times", func(t *testing.T) {
		repeated := Repeat("b", 7)
		expected := "bbbbbbb"
		assertCorrectMessage(t, repeated, expected)
	})

	t.Run("return single character when integer is negative", func(t *testing.T) {
		repeated := Repeat("c", -2)
		expected := "c"
		assertCorrectMessage(t, repeated, expected)
	})

	t.Run("return single character when integer is 0", func(t *testing.T) {
		repeated := Repeat("d", 0)
		expected := "d"
		assertCorrectMessage(t, repeated, expected)
	})
}

func BenchmarkRepeat(b *testing.B) {
	for b.Loop() {
		Repeat("a", 5)
	}
}

func ExampleRepeat() {
	repeated := Repeat("a", 5)
	fmt.Println(repeated)
	// Output: aaaaa
}

func assertCorrectMessage(t testing.TB, got, expected string) {
	t.Helper()
	if got != expected {
		t.Errorf("expected %q but got %q", expected, got)
	}
}
