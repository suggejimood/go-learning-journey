package timex

import (
	"testing"
	"time"

	basics "github.com/suggejimood/go-learning-journey/01-basics"
)

func TestFormatAndParse(t *testing.T) {
	ts := time.Date(2026, 12, 16, 9, 5, 0, 0, time.UTC)

	if got := FormatTR(ts); got != "16.12.2026 09:05" {
		t.Errorf("FormatTR = %q", got)
	}

	parsed, err := ParseTR("16.12.2026 09:05")
	if err != nil || !parsed.Equal(ts) {
		t.Errorf("ParseTR = %v, %v", parsed, err)
	}
	if _, err := ParseTR("2026-12-16"); err == nil {
		t.Error("yanlış biçimde hata bekleniyordu")
	}
}

func TestToIstanbul(t *testing.T) {
	utc := time.Date(2026, 12, 16, 9, 0, 0, 0, time.UTC)

	ist, err := ToIstanbul(utc)
	if err != nil {
		t.Fatal(err)
	}
	if ist.Hour() != 12 || !ist.Equal(utc) {
		t.Errorf("İstanbul saati = %v (aynı an, saat 12 olmalı)", ist)
	}
}

func TestDiffDaysHours(t *testing.T) {
	a := time.Date(2026, 12, 1, 8, 0, 0, 0, time.UTC)
	b := time.Date(2026, 12, 3, 20, 0, 0, 0, time.UTC)

	if d, h := DiffDaysHours(a, b); d != 2 || h != 12 {
		t.Errorf("DiffDaysHours = %d gün %d saat", d, h)
	}
	if d, h := DiffDaysHours(b, a); d != 2 || h != 12 {
		t.Errorf("ters sıra = %d gün %d saat", d, h)
	}
}

func TestAge(t *testing.T) {
	birth := time.Date(1998, 6, 15, 0, 0, 0, 0, time.UTC)

	tests := []struct {
		now  time.Time
		want int
	}{
		{time.Date(2026, 6, 14, 0, 0, 0, 0, time.UTC), 27},
		{time.Date(2026, 6, 15, 0, 0, 0, 0, time.UTC), 28},
		{time.Date(2026, 12, 16, 0, 0, 0, 0, time.UTC), 28},
	}

	for _, tt := range tests {
		if got := Age(birth, tt.now); got != tt.want {
			t.Errorf("Age(%s) = %d, want %d", tt.now.Format("2006-01-02"), got, tt.want)
		}
	}
}

func TestAddBusinessDays(t *testing.T) {
	friday := time.Date(2026, 12, 18, 0, 0, 0, 0, time.UTC)

	tests := []struct {
		n    int
		want string
	}{
		{1, "2026-12-21"},
		{5, "2026-12-25"},
		{-1, "2026-12-17"},
		{0, "2026-12-18"},
	}

	for _, tt := range tests {
		if got := AddBusinessDays(friday, tt.n).Format("2006-01-02"); got != tt.want {
			t.Errorf("AddBusinessDays(Cuma, %d) = %s, want %s", tt.n, got, tt.want)
		}
	}
}

func TestFormatLogAt(t *testing.T) {
	now := time.Date(2026, 12, 16, 23, 15, 0, 0, time.UTC)
	want := "2026-12-16 23:15:00 [WARN] disk dolmak üzere"

	if got := FormatLogAt(basics.Warn, "disk dolmak üzere", now); got != want {
		t.Errorf("FormatLogAt = %q", got)
	}
}
