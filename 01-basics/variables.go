package basics

import "fmt"

func ZeroValues() string {
	var stringVar string
	var floatVar float64
	var intVar int
	var intPointerVar *int
	var boolVar bool

	return fmt.Sprintf("string: %q, float: %v, int: %d, pointer: %v, bool: %v", stringVar, floatVar, intVar, intPointerVar, boolVar)
}

func DeclarationStyles() string {
	var name string = "Mehmet"
	var age = 28
	height := 186

	return fmt.Sprintf("Name: %s, Age: %d, Height: %d", name, age, height)
}
