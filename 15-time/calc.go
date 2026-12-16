package timex

import "time"

func DiffDaysHours(a, b time.Time) (days, hours int) {
	d := b.Sub(a)
	if d < 0 {
		d = -d
	}

	totalHours := int(d.Hours())
	return totalHours / 24, totalHours % 24
}

func Age(birth, now time.Time) int {
	age := now.Year() - birth.Year()

	if now.Month() < birth.Month() || (now.Month() == birth.Month() && now.Day() < birth.Day()) {
		age--
	}

	return age
}

func AddBusinessDays(t time.Time, n int) time.Time {
	step := 1
	if n < 0 {
		step, n = -1, -n
	}

	for n > 0 {
		t = t.AddDate(0, 0, step)
		if wd := t.Weekday(); wd != time.Saturday && wd != time.Sunday {
			n--
		}
	}

	return t
}
