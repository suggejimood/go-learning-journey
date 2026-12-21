package controlflow

import (
	"slices"
	"testing"
)

func TestGrade(t *testing.T) {
	tests := []struct {
		score int
		want  string
	}{
		{-5, "geçersiz"},
		{0, "F"},
		{49, "F"},
		{50, "E"},
		{59, "E"},
		{60, "D"},
		{75, "C"},
		{89, "B"},
		{90, "A"},
		{100, "A"},
		{101, "geçersiz"},
	}

	for _, tt := range tests {
		if got := Grade(tt.score); got != tt.want {
			t.Errorf("Grade(%d) = %q, want %q", tt.score, got, tt.want)
		}
		if got := GradeSwitch(tt.score); got != tt.want {
			t.Errorf("GradeSwitch(%d) = %q, want %q", tt.score, got, tt.want)
		}
	}
}

func TestDayType(t *testing.T) {
	tests := map[string]string{
		"Cumartesi": "Hafta sonu",
		"Pazar":     "Hafta sonu",
		"Salı":      "Hafta içi",
		"Elma":      "Tanımsız",
	}

	for day, want := range tests {
		if got := DayType(day); got != want {
			t.Errorf("DayType(%q) = %q, want %q", day, got, want)
		}
	}
}

func TestFizzBuzz(t *testing.T) {
	want := []string{"1", "2", "Fizz", "4", "Buzz", "Fizz", "7", "8", "Fizz", "Buzz", "11", "Fizz", "13", "14", "FizzBuzz"}
	if got := FizzBuzz(15); !slices.Equal(got, want) {
		t.Errorf("FizzBuzz(15) = %v, want %v", got, want)
	}
	if got := FizzBuzz(0); len(got) != 0 {
		t.Errorf("FizzBuzz(0) = %v, want empty", got)
	}
}

func TestSums(t *testing.T) {
	tests := []struct{ n, want int }{
		{-5, 0}, {0, 0}, {1, 1}, {10, 55}, {100, 5050},
	}

	for _, tt := range tests {
		if got := SumClassic(tt.n); got != tt.want {
			t.Errorf("SumClassic(%d) = %d, want %d", tt.n, got, tt.want)
		}
		if got := SumWhile(tt.n); got != tt.want {
			t.Errorf("SumWhile(%d) = %d, want %d", tt.n, got, tt.want)
		}
		if got := SumInfinite(tt.n); got != tt.want {
			t.Errorf("SumInfinite(%d) = %d, want %d", tt.n, got, tt.want)
		}
	}
}

func TestSliceHelpers(t *testing.T) {
	if got := FirstNegative([]int{4, -2, 7, -9}); got != 1 {
		t.Errorf("FirstNegative = %d, want 1", got)
	}
	if got := FirstNegative([]int{1, 2}); got != -1 {
		t.Errorf("FirstNegative = %d, want -1", got)
	}
	if got := SumOdd([]int{1, 2, 3, 4, 5}); got != 9 {
		t.Errorf("SumOdd = %d, want 9", got)
	}
	if got := SumOdd([]int{-3, 2}); got != -3 {
		t.Errorf("SumOdd = %d, want -3", got)
	}
}

func TestHasAccess(t *testing.T) {
	perms := map[string]bool{"mehmet": true, "ayse": false}

	if !HasAccess(perms, "mehmet") {
		t.Error("mehmet'in yetkisi olmalı")
	}
	if HasAccess(perms, "ayse") || HasAccess(perms, "ali") || HasAccess(nil, "ali") {
		t.Error("ayse, ali ve nil map için false bekleniyordu")
	}
}

func TestFindPair(t *testing.T) {
	i, j, ok := FindPair([]int{2, 7, 11, 15}, 9)
	if !ok || i != 0 || j != 1 {
		t.Errorf("FindPair = (%d, %d, %v), want (0, 1, true)", i, j, ok)
	}
	if _, _, ok := FindPair([]int{1, 2}, 10); ok {
		t.Error("çift bulunmamalıydı")
	}
}

func TestCountdown(t *testing.T) {
	tests := []struct {
		n    int
		want []int
	}{
		{3, []int{3, 2, 1}},
		{1, []int{1}},
		{0, []int{}},
		{-2, []int{}},
	}

	for _, tt := range tests {
		if got := Countdown(tt.n); !slices.Equal(got, tt.want) {
			t.Errorf("Countdown(%d) = %v, want %v", tt.n, got, tt.want)
		}
	}
}
