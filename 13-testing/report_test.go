package testlab

import (
	"os"
	"testing"
)

func TestWriteReport(t *testing.T) {
	dir := t.TempDir()

	cleaned := false
	t.Cleanup(func() { cleaned = true })

	path, err := WriteReport(dir, "rapor.txt", []string{"satır 1", "satır 2"})
	if err != nil {
		t.Fatalf("WriteReport hata döndü: %v", err)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("dosya okunamadı: %v", err)
	}

	if got, want := string(data), "satır 1\nsatır 2\n"; got != want {
		t.Errorf("içerik = %q, want %q", got, want)
	}

	if cleaned {
		t.Error("Cleanup test bitmeden çalışmamalı")
	}
}

func TestWriteReportInvalidDir(t *testing.T) {
	if _, err := WriteReport("/olmayan/klasor/yolu", "x.txt", nil); err == nil {
		t.Error("olmayan bir klasöre yazarken hata bekleniyordu")
	}
}
