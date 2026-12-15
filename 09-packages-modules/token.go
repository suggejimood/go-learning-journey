package packagesmodules

import "github.com/suggejimood/go-learning-journey/09-packages-modules/internal/secret"

func MaskedToken() string {
	return mask(secret.Token())
}

func mask(s string) string {
	runes := []rune(s)
	if len(runes) <= 4 {
		return s
	}

	for i := 0; i < len(runes)-4; i++ {
		runes[i] = '*'
	}

	return string(runes)
}
