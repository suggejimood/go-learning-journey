package functions

import (
	"errors"
	"testing"
)

func TestDivide(t *testing.T) {
	if got, err := Divide(7, 2); err != nil || got != 3.5 {
		t.Errorf("Divide(7, 2) = %v, %v", got, err)
	}
	if _, err := Divide(1, 0); err == nil {
		t.Error("sıfıra bölmede hata bekleniyordu")
	}
}

func TestMinMax(t *testing.T) {
	tests := []struct {
		nums   []int
		lo, hi int
	}{
		{[]int{5, 8, 3}, 3, 8},
		{[]int{-2, -9, -4}, -9, -2},
		{[]int{7}, 7, 7},
	}

	for _, tt := range tests {
		lo, hi, err := MinMax(tt.nums...)
		if err != nil || lo != tt.lo || hi != tt.hi {
			t.Errorf("MinMax(%v) = %d, %d, %v", tt.nums, lo, hi, err)
		}
	}

	if _, _, err := MinMax(); err == nil {
		t.Error("boş girdide hata bekleniyordu")
	}
}

func TestFactorialAndFibonacci(t *testing.T) {
	for n, want := range map[int]int{0: 1, 1: 1, 5: 120, 10: 3628800} {
		if got := Factorial(n); got != want {
			t.Errorf("Factorial(%d) = %d, want %d", n, got, want)
		}
		if got := FactorialRecursive(n); got != want {
			t.Errorf("FactorialRecursive(%d) = %d, want %d", n, got, want)
		}
	}

	for n, want := range map[int]int{0: 0, 1: 1, 2: 1, 10: 55, 20: 6765} {
		if got := Fibonacci(n); got != want {
			t.Errorf("Fibonacci(%d) = %d, want %d", n, got, want)
		}
		if got := FibonacciMemo(n); got != want {
			t.Errorf("FibonacciMemo(%d) = %d, want %d", n, got, want)
		}
	}
}

func TestCalculate(t *testing.T) {
	tests := []struct {
		op      string
		want    float64
		wantErr bool
	}{
		{"+", 14, false},
		{"-", 6, false},
		{"*", 40, false},
		{"/", 2.5, false},
		{"%", 0, true},
	}

	for _, tt := range tests {
		got, err := Calculate(10, 4, tt.op)
		if (err != nil) != tt.wantErr || got != tt.want {
			t.Errorf("Calculate(10, 4, %q) = %v, %v", tt.op, got, err)
		}
	}

	if _, err := Calculate(1, 0, "/"); err == nil {
		t.Error("sıfıra bölmede hata bekleniyordu")
	}
}

func TestClosures(t *testing.T) {
	a, b := NewCounter(), NewCounter()
	a()
	a()
	if got := a(); got != 3 {
		t.Errorf("a() = %d, want 3", got)
	}
	if got := b(); got != 1 {
		t.Errorf("b() = %d, want 1 (sayaçlar bağımsız olmalı)", got)
	}

	nums := []int{1, 2, 3}
	doubled := Apply(nums, func(n int) int { return n * 2 })
	if doubled[2] != 6 || nums[2] != 3 {
		t.Errorf("Apply = %v, orijinal = %v", doubled, nums)
	}
}

func TestMathLib(t *testing.T) {
	in := []int{5, 1, 4, 2, 3, 3}

	if got, _ := Median(in...); got != 3 {
		t.Errorf("Median = %v, want 3", got)
	}
	if in[0] != 5 {
		t.Error("Median orijinal slice'ı değiştirmemeli")
	}
	if got, _ := Mode(4, 4, 2, 2, 9); got != 2 {
		t.Errorf("Mode = %d, want 2", got)
	}
	if _, err := Average(); !errors.Is(err, ErrEmptyInput) {
		t.Errorf("Average() hata = %v, want ErrEmptyInput", err)
	}
	if got, _ := Power(2, 10); got != 1024 {
		t.Errorf("Power(2, 10) = %d", got)
	}
	if GCD(48, 18) != 6 || LCM(4, 6) != 12 {
		t.Error("GCD/LCM yanlış")
	}
	if !IsPrime(29) || IsPrime(1) || IsPrime(15) {
		t.Error("IsPrime yanlış")
	}
}
