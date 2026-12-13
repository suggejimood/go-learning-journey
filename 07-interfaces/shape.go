package iface

import (
	"fmt"
	"math"
)

type Shape interface {
	Area() float64
	Perimeter() float64
}

type Rectangle struct {
	Width  float64
	Height float64
}

func (r Rectangle) Area() float64 {
	return r.Width * r.Height
}

func (r Rectangle) Perimeter() float64 {
	return 2 * (r.Width + r.Height)
}

func (r Rectangle) String() string {
	return fmt.Sprintf("Dikdörtgen(%gx%g)", r.Width, r.Height)
}

type Circle struct {
	Radius float64
}

func (c Circle) Area() float64 {
	return math.Pi * c.Radius * c.Radius
}

func (c Circle) Perimeter() float64 {
	return 2 * math.Pi * c.Radius
}

func (c Circle) String() string {
	return fmt.Sprintf("Daire(r=%g)", c.Radius)
}

type Triangle struct {
	A, B, C float64
}

func (t Triangle) Area() float64 {
	s := t.Perimeter() / 2
	return math.Sqrt(max(0, s*(s-t.A)*(s-t.B)*(s-t.C)))
}

func (t Triangle) Perimeter() float64 {
	return t.A + t.B + t.C
}

func (t Triangle) String() string {
	return fmt.Sprintf("Üçgen(%g, %g, %g)", t.A, t.B, t.C)
}

var (
	_ Shape = Rectangle{}
	_ Shape = Circle{}
	_ Shape = Triangle{}
)

func TotalArea(shapes ...Shape) float64 {
	total := 0.0
	for _, s := range shapes {
		total += s.Area()
	}
	return total
}

func Describe(v any) string {
	switch x := v.(type) {
	case nil:
		return "nil"
	case int:
		return fmt.Sprintf("int: %d", x)
	case string:
		return fmt.Sprintf("string: %q", x)
	case bool:
		return fmt.Sprintf("bool: %t", x)
	case Shape:
		return fmt.Sprintf("şekil: %s, alan %.2f", x, x.Area())
	default:
		return fmt.Sprintf("bilinmeyen type: %T", x)
	}
}

func AsCircle(s Shape) (Circle, bool) {
	c, ok := s.(Circle)
	return c, ok
}
