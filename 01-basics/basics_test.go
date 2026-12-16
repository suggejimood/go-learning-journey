package basics

import (
	"math"
	"testing"
)

func TestTemperatureConversion(t *testing.T) {
	tests := []struct {
		c Celsius
		f Fahrenheit
	}{
		{0, 32},
		{100, 212},
		{-40, -40},
		{37, 98.6},
	}

	for _, tt := range tests {
		if got := CToF(tt.c); math.Abs(float64(got-tt.f)) > 1e-9 {
			t.Errorf("CToF(%v) = %v, want %v", tt.c, got, tt.f)
		}
		if got := FToC(tt.f); math.Abs(float64(got-tt.c)) > 1e-9 {
			t.Errorf("FToC(%v) = %v, want %v", tt.f, got, tt.c)
		}
	}
}

func TestConversions(t *testing.T) {
	if got := TruncateToInt(2.9); got != 2 {
		t.Errorf("TruncateToInt(2.9) = %d, want 2", got)
	}
	if got := TruncateToInt(-2.9); got != -2 {
		t.Errorf("TruncateToInt(-2.9) = %d, want -2", got)
	}
	if got := IntToString(42); got != "42" {
		t.Errorf("IntToString(42) = %q, want %q", got, "42")
	}
}

func TestWeekday(t *testing.T) {
	tests := []struct {
		day     Weekday
		name    string
		weekend bool
	}{
		{Monday, "Pazartesi", false},
		{Friday, "Cuma", false},
		{Saturday, "Cumartesi", true},
		{Sunday, "Pazar", true},
		{Weekday(42), "Bilinmeyen", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.day.String(); got != tt.name {
				t.Errorf("String() = %q, want %q", got, tt.name)
			}
			if got := IsWeekend(tt.day); got != tt.weekend {
				t.Errorf("IsWeekend() = %v, want %v", got, tt.weekend)
			}
		})
	}
}

func TestLogger(t *testing.T) {
	if got := Log(Info, Warn, "disk dolmak üzere"); got != "[WARN] disk dolmak üzere" {
		t.Errorf("Log = %q", got)
	}
	if got := Log(Info, Debug, "detay"); got != "" {
		t.Errorf("Debug mesajı Info seviyesinde yazılmamalı, got %q", got)
	}
	if got := LogLevel(9).String(); got != "UNKNOWN" {
		t.Errorf("LogLevel(9).String() = %q", got)
	}
}
