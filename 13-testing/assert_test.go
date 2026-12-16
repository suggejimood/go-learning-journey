package testlab

import "testing"

func assertEqual[T comparable](t *testing.T, got, want T) {
	t.Helper()
	if got != want {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestAssertEqual(t *testing.T) {
	assertEqual(t, Greet("Go"), "Merhaba, Go!")
	assertEqual(t, len(Greet("")), len("Merhaba, misafir!"))
}
