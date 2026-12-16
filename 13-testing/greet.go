package testlab

import (
	"fmt"
	"strings"
)

func Greet(name string) string {
	name = strings.TrimSpace(name)
	if name == "" {
		name = "misafir"
	}
	return fmt.Sprintf("Merhaba, %s!", name)
}
