package controlflow

func DayType(day string) string {
	var result string

	switch day {
	case "Cumartesi", "Pazar":
		result = "Hafta sonu"
	case "Pazartesi", "Salı", "Çarşamba", "Perşembe", "Cuma":
		result = "Hafta içi"
	default:
		result = "Tanımsız"
	}

	return result
}
