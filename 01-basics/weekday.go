package basics

type Weekday int

const (
	Monday Weekday = iota + 1
	Tuesday
	Wednesday
	Thursday
	Friday
	Saturday
	Sunday
)

func (d Weekday) String() string {
	switch d {
	case Monday:
		return "Pazartesi"
	case Tuesday:
		return "Salı"
	case Wednesday:
		return "Çarşamba"
	case Thursday:
		return "Perşembe"
	case Friday:
		return "Cuma"
	case Saturday:
		return "Cumartesi"
	case Sunday:
		return "Pazar"
	default:
		return "Bilinmeyen"
	}
}

func IsWeekend(d Weekday) bool {
	return d == Saturday || d == Sunday
}
