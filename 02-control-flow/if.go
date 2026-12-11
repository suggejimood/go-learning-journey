package controlflow

func Grade(grade int) string {
	var gradeChar string

	if grade <= 100 && grade >= 90 {
		gradeChar = "A"
	} else if grade < 90 && grade >= 80 {
		gradeChar = "B"
	} else if grade < 80 && grade >= 70 {
		gradeChar = "C"
	} else if grade < 70 && grade >= 60 {
		gradeChar = "D"
	} else if grade < 60 && grade >= 50 {
		gradeChar = "E"
	} else if grade < 50 && grade >= 0 {
		gradeChar = "F"
	} else {
		gradeChar = "geçersiz"
	}

	return gradeChar
}
