package functions

import (
	"errors"
	"fmt"
)

type Operation func(a, b float64) float64

var operations = map[string]Operation{
	"+": func(a, b float64) float64 { return a + b },
	"-": func(a, b float64) float64 { return a - b },
	"*": func(a, b float64) float64 { return a * b },
	"/": func(a, b float64) float64 { return a / b },
}

func Calculate(a, b float64, op string) (float64, error) {
	operation, ok := operations[op]
	if !ok {
		return 0, fmt.Errorf("bilinmeyen operatör: %q", op)
	}

	if op == "/" && b == 0 {
		return 0, errors.New("sıfıra bölünemez")
	}

	return operation(a, b), nil
}
