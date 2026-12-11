package controlflow

func GradeSwitch(grade int) string {
	switch {
	case grade < 0 || grade > 100:
		return "geçersiz"
	case grade >= 90:
		return "A"
	case grade >= 80:
		return "B"
	case grade >= 70:
		return "C"
	case grade >= 60:
		return "D"
	case grade >= 50:
		return "E"
	default:
		return "F"
	}
}
