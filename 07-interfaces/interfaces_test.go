package iface

import (
	"errors"
	"math"
	"testing"
)

func TestShapes(t *testing.T) {
	tests := []struct {
		shape     Shape
		area, per float64
	}{
		{Rectangle{3, 4}, 12, 14},
		{Circle{1}, math.Pi, 2 * math.Pi},
		{Triangle{3, 4, 5}, 6, 12},
	}

	for _, tt := range tests {
		if math.Abs(tt.shape.Area()-tt.area) > 1e-9 || math.Abs(tt.shape.Perimeter()-tt.per) > 1e-9 {
			t.Errorf("%v: alan %v, çevre %v", tt.shape, tt.shape.Area(), tt.shape.Perimeter())
		}
	}

	if got := TotalArea(Rectangle{3, 4}, Triangle{3, 4, 5}); got != 18 {
		t.Errorf("TotalArea = %v, want 18", got)
	}
}

func TestDescribeAndAssert(t *testing.T) {
	tests := map[any]string{
		42:   "int: 42",
		"go": `string: "go"`,
		true: "bool: true",
		3.14: "bilinmeyen type: float64",
	}
	for v, want := range tests {
		if got := Describe(v); got != want {
			t.Errorf("Describe(%v) = %q, want %q", v, got, want)
		}
	}
	if Describe(nil) != "nil" {
		t.Error("Describe(nil) yanlış")
	}

	if _, ok := AsCircle(Rectangle{1, 1}); ok {
		t.Error("Rectangle bir Circle değil")
	}
	if c, ok := AsCircle(Circle{2}); !ok || c.Radius != 2 {
		t.Error("AsCircle(Circle) başarısız")
	}
}

type fakeNotifier struct {
	sent []string
	err  error
}

func (f *fakeNotifier) Send(to, msg string) error {
	if f.err != nil {
		return f.err
	}
	f.sent = append(f.sent, to+":"+msg)
	return nil
}

func TestNotifyAllWithFake(t *testing.T) {
	ok := &fakeNotifier{}
	broken := &fakeNotifier{err: errors.New("servis kapalı")}

	errs := NotifyAll([]Notifier{ok, broken}, "mehmet", "merhaba")

	if len(ok.sent) != 1 || ok.sent[0] != "mehmet:merhaba" {
		t.Errorf("başarılı notifier çağrılmadı: %v", ok.sent)
	}
	if len(errs) != 1 || !errors.Is(errs[0], broken.err) {
		t.Errorf("errs = %v", errs)
	}
}

func TestMemoryStorage(t *testing.T) {
	var s Storage = NewMemoryStorage()

	data := []byte("değer")
	if err := s.Save("k", data); err != nil {
		t.Fatal(err)
	}
	data[0] = 'X'

	got, err := s.Load("k")
	if err != nil || string(got) != "değer" {
		t.Errorf("Load = %q, %v (kayıt dış değişiklikten etkilenmemeli)", got, err)
	}
	if _, err := s.Load("yok"); !errors.Is(err, ErrNotFound) {
		t.Errorf("err = %v, want ErrNotFound", err)
	}
}
