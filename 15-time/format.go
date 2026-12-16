package timex

import (
	"time"
	_ "time/tzdata"
)

const layoutTR = "02.01.2006 15:04"

func FormatTR(t time.Time) string {
	return t.Format(layoutTR)
}

func ParseTR(s string) (time.Time, error) {
	return time.Parse(layoutTR, s)
}

func ToIstanbul(t time.Time) (time.Time, error) {
	loc, err := time.LoadLocation("Europe/Istanbul")
	if err != nil {
		return time.Time{}, err
	}
	return t.In(loc), nil
}
