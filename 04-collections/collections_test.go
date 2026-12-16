package collections

import (
	"slices"
	"testing"
)

func TestIdentityMatrix(t *testing.T) {
	want := [3][3]int{{1, 0, 0}, {0, 1, 0}, {0, 0, 1}}
	if got := IdentityMatrix(); got != want {
		t.Errorf("IdentityMatrix() = %v, want %v", got, want)
	}
}

func TestModifyArray(t *testing.T) {
	arr := [3]int{1, 2, 3}
	ModifyArray(arr)
	if arr[0] != 1 {
		t.Errorf("ModifyArray orijinal array'i değiştirmemeli, got %v", arr)
	}

	ModifyArrayPtr(&arr)
	if arr[0] != 100 {
		t.Errorf("ModifyArrayPtr orijinal array'i değiştirmeli, got %v", arr)
	}
}

func TestRemoveAt(t *testing.T) {
	s := []int{10, 20, 30, 40}

	tests := []struct {
		i       int
		want    []int
		wantErr bool
	}{
		{0, []int{20, 30, 40}, false},
		{2, []int{10, 20, 40}, false},
		{3, []int{10, 20, 30}, false},
		{4, nil, true},
		{-1, nil, true},
	}

	for _, tt := range tests {
		got, err := RemoveAt(s, tt.i)
		if (err != nil) != tt.wantErr || !slices.Equal(got, tt.want) {
			t.Errorf("RemoveAt(%d) = %v, %v", tt.i, got, err)
		}
	}

	if !slices.Equal(s, []int{10, 20, 30, 40}) {
		t.Errorf("orijinal slice değişti: %v", s)
	}
}

func TestSearch(t *testing.T) {
	s := []int{1, 2, 3, 4}

	if got := Reverse(s); !slices.Equal(got, []int{4, 3, 2, 1}) || s[0] != 1 {
		t.Errorf("Reverse = %v, orijinal = %v", got, s)
	}
	if IndexOf(s, 3) != 2 || IndexOf(s, 9) != -1 {
		t.Error("IndexOf yanlış")
	}
	if !Contains(s, 4) || Contains(s, 0) {
		t.Error("Contains yanlış")
	}
}

func TestSafeSubSlice(t *testing.T) {
	orig := []int{10, 20, 30, 40, 50}

	sub := SafeSubSlice(orig, 1, 3)
	_ = append(sub, 99)

	if orig[3] != 40 {
		t.Errorf("SafeSubSlice'a append orijinali bozmamalı, got %v", orig)
	}
	if SafeSubSlice(orig, 3, 1) != nil {
		t.Error("geçersiz aralıkta nil bekleniyordu")
	}
}

func TestWords(t *testing.T) {
	freq := WordFrequency([]string{"go", "rust", "go"})
	if freq["go"] != 2 || freq["rust"] != 1 {
		t.Errorf("WordFrequency = %v", freq)
	}
	if got := SortedKeys(freq); !slices.Equal(got, []string{"go", "rust"}) {
		t.Errorf("SortedKeys = %v", got)
	}
	if got := GroupByLength([]string{"ışık", "rust"})[4]; len(got) != 2 {
		t.Errorf("GroupByLength rune sayısına göre gruplamalı, got %v", got)
	}
}

func TestPointers(t *testing.T) {
	x := 21
	if !Double(&x) || x != 42 {
		t.Errorf("Double: x = %d", x)
	}
	if Double(nil) {
		t.Error("Double(nil) false dönmeli")
	}

	a, b := 1, 2
	Swap(&a, &b)
	if a != 2 || b != 1 {
		t.Errorf("Swap: a=%d b=%d", a, b)
	}
}

func TestCapGrowth(t *testing.T) {
	got := CapGrowth(10)
	if len(got) != 10 || got[0] != 1 {
		t.Errorf("CapGrowth(10) = %v", got)
	}
	if !slices.IsSorted(got) {
		t.Errorf("capacity hiçbir zaman küçülmemeli: %v", got)
	}
}
