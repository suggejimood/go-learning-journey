package packagesmodules

import (
	"slices"
	"testing"

	"github.com/suggejimood/go-learning-journey/09-packages-modules/mathx"
)

func TestInitOrder(t *testing.T) {
	want := []string{"package level variable", "init 1", "init 2"}
	if got := InitOrder(); !slices.Equal(got, want) {
		t.Errorf("InitOrder = %v, want %v", got, want)
	}
}

func TestMaskedToken(t *testing.T) {
	if got := MaskedToken(); got != "*******2026" {
		t.Errorf("MaskedToken = %q", got)
	}
}

func TestReport(t *testing.T) {
	if got := Report(1, 2, 3, 4); got != "toplam 10, ortalama 2.50" {
		t.Errorf("Report = %q", got)
	}
	if got := Report(); got != "rapor oluşturulamadı: boş girdi" {
		t.Errorf("Report() = %q", got)
	}
	if mathx.Sum(5, 5) != 10 {
		t.Error("mathx.Sum yanlış")
	}
}
