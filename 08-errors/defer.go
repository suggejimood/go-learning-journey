package errs

import (
	"errors"
	"fmt"
	"strings"
)

func DeferOrder() (order []string) {
	for i := 1; i <= 3; i++ {
		defer func(n int) {
			order = append(order, fmt.Sprintf("defer %d", n))
		}(i)
	}

	return nil
}

func LoadConfig(name string) (err error) {
	defer func() {
		if err != nil {
			err = fmt.Errorf("config %q yüklenemedi: %w", name, err)
		}
	}()

	if name == "" {
		return errors.New("dosya adı boş")
	}

	if !strings.HasSuffix(name, ".env") {
		return errors.New("desteklenmeyen uzantı")
	}

	return nil
}

func SafeDivide(a, b int) (result int, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("panic yakalandı: %v", r)
		}
	}()

	return a / b, nil
}
