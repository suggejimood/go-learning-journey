package generics

import (
	"slices"
	"strconv"
	"testing"
)

func TestFunctional(t *testing.T) {
	nums := []int{1, 2, 3, 4, 5}

	if got := Map(nums, strconv.Itoa); !slices.Equal(got, []string{"1", "2", "3", "4", "5"}) {
		t.Errorf("Map = %v", got)
	}
	if got := Filter(nums, func(n int) bool { return n%2 == 0 }); !slices.Equal(got, []int{2, 4}) {
		t.Errorf("Filter = %v", got)
	}
	if got := Reduce(nums, 0, func(a, n int) int { return a + n }); got != 15 {
		t.Errorf("Reduce = %d", got)
	}
}

func TestNumbers(t *testing.T) {
	if Sum(1, 2, 3) != 6 || Sum(1.5, 2.5) != 4 || Sum[int64]() != 0 {
		t.Error("Sum yanlış")
	}
	if Max(3, 7) != 7 || Min("elma", "armut") != "armut" {
		t.Error("Max/Min yanlış")
	}
	for _, tt := range []struct{ v, want int }{{15, 10}, {-3, 0}, {5, 5}} {
		if got := Clamp(tt.v, 0, 10); got != tt.want {
			t.Errorf("Clamp(%d) = %d", tt.v, got)
		}
	}
}

func TestComparable(t *testing.T) {
	if got := Unique([]int{3, 1, 3, 2, 1}); !slices.Equal(got, []int{3, 1, 2}) {
		t.Errorf("Unique = %v", got)
	}
	if got := CountOccurrences([]string{"go", "go", "rust"}); got["go"] != 2 {
		t.Errorf("CountOccurrences = %v", got)
	}
	if !Contains([]string{"a", "b"}, "b") {
		t.Error("Contains yanlış")
	}
}

func TestStack(t *testing.T) {
	var s Stack[string]
	s.Push("a")
	s.Push("b")

	if v, ok := s.Pop(); !ok || v != "b" {
		t.Errorf("Pop = %q, %v", v, ok)
	}
	if v, ok := s.Peek(); !ok || v != "a" {
		t.Errorf("Peek = %q, %v", v, ok)
	}
	s.Pop()
	if v, ok := s.Pop(); ok || v != "" {
		t.Errorf("boş stack'te Pop = %q, %v", v, ok)
	}
}

func TestPairsAndSet(t *testing.T) {
	got := SortedPairs(map[string]int{"c": 3, "a": 1, "b": 2})
	want := []Pair[string, int]{{"a", 1}, {"b", 2}, {"c", 3}}
	if !slices.Equal(got, want) {
		t.Errorf("SortedPairs = %v", got)
	}

	a, b := NewSet(1, 2, 3), NewSet(2, 3, 4)
	if got := SortedValues(a.Union(b)); !slices.Equal(got, []int{1, 2, 3, 4}) {
		t.Errorf("Union = %v", got)
	}
	if got := SortedValues(a.Intersect(b)); !slices.Equal(got, []int{2, 3}) {
		t.Errorf("Intersect = %v", got)
	}
}
