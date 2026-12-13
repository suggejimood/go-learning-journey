package iface

import (
	"errors"
	"fmt"
	"strings"
	"unicode"
)

type Notifier interface {
	Send(to, msg string) error
}

type EmailNotifier struct{}

func (EmailNotifier) Send(to, msg string) error {
	if !strings.Contains(to, "@") {
		return fmt.Errorf("geçersiz e-posta adresi: %q", to)
	}
	return nil
}

type SMSNotifier struct{}

func (SMSNotifier) Send(to, msg string) error {
	if len(to) < 10 || strings.IndexFunc(to, func(r rune) bool { return !unicode.IsDigit(r) }) != -1 {
		return fmt.Errorf("geçersiz telefon numarası: %q", to)
	}
	return nil
}

type PushNotifier struct{}

func (PushNotifier) Send(to, msg string) error {
	if strings.TrimSpace(to) == "" {
		return errors.New("push token boş olamaz")
	}
	return nil
}

var (
	_ Notifier = EmailNotifier{}
	_ Notifier = SMSNotifier{}
	_ Notifier = PushNotifier{}
)

func NotifyAll(ns []Notifier, to, msg string) []error {
	var errs []error

	for _, n := range ns {
		if err := n.Send(to, msg); err != nil {
			errs = append(errs, fmt.Errorf("%T: %w", n, err))
		}
	}

	return errs
}
