package structsmethods

type Point struct {
	X int
	Y int
}

func SamePoint(a, b Point) bool {
	return a == b
}
