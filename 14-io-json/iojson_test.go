package iojson

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestLines(t *testing.T) {
	path := filepath.Join(t.TempDir(), "notlar.txt")
	want := []string{"birinci satır", "ikinci satır", "üçüncü"}

	if err := WriteLines(path, want); err != nil {
		t.Fatalf("WriteLines: %v", err)
	}

	got, err := ReadLines(path)
	if err != nil || !slices.Equal(got, want) {
		t.Errorf("ReadLines = %v, %v", got, err)
	}

	if ok, err := FileExists(path); !ok || err != nil {
		t.Errorf("FileExists(var olan) = %v, %v", ok, err)
	}
	if ok, err := FileExists(path + ".yok"); ok || err != nil {
		t.Errorf("FileExists(olmayan) = %v, %v", ok, err)
	}
	if _, err := ReadLines(path + ".yok"); err == nil {
		t.Error("olmayan dosyada hata bekleniyordu")
	}
}

func TestParseEnvReader(t *testing.T) {
	env, err := ParseEnvReader(strings.NewReader("PORT=8080\n# yorum\nDEBUG=true\n"))
	if err != nil || env["PORT"] != "8080" || env["DEBUG"] != "true" {
		t.Errorf("ParseEnvReader = %v, %v", env, err)
	}
}

type user struct {
	Name  string   `json:"name"`
	Tags  []string `json:"tags"`
	email string
}

func TestJSON(t *testing.T) {
	path := filepath.Join(t.TempDir(), "user.json")
	in := user{Name: "Mehmet", Tags: []string{"go"}, email: "gizli"}

	if err := SaveJSON(path, in); err != nil {
		t.Fatal(err)
	}

	var out user
	if err := LoadJSON(path, &out); err != nil || out.Name != "Mehmet" || out.email != "" {
		t.Errorf("LoadJSON = %+v, %v (unexported alan kaydedilmemeli)", out, err)
	}

	var strict user
	if err := DecodeStrict(strings.NewReader(`{"name":"A","yas":3}`), &strict); err == nil {
		t.Error("bilinmeyen alanda hata bekleniyordu")
	}

	nilTags, _ := json.Marshal(user{Name: "A"})
	emptyTags, _ := json.Marshal(user{Name: "A", Tags: []string{}})
	if !strings.Contains(string(nilTags), `"tags":null`) || !strings.Contains(string(emptyTags), `"tags":[]`) {
		t.Errorf("nil slice null, boş slice [] olmalı: %s / %s", nilTags, emptyTags)
	}
}

func TestMoney(t *testing.T) {
	tests := map[Money]string{
		123450:    "1.234,50 TL",
		5:         "0,05 TL",
		100:       "1,00 TL",
		-250075:   "-2.500,75 TL",
		123456789: "1.234.567,89 TL",
	}
	for m, want := range tests {
		if got := m.String(); got != want {
			t.Errorf("Money(%d) = %q, want %q", int64(m), got, want)
		}
	}

	data, _ := json.Marshal(struct {
		Price Money `json:"price"`
	}{123450})
	if string(data) != `{"price":"1.234,50 TL"}` {
		t.Errorf("MarshalJSON = %s", data)
	}
}

func TestListGoFiles(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"a.go", "b.txt", "sub/c.go", ".git/d.go"} {
		path := filepath.Join(dir, name)
		_ = os.MkdirAll(filepath.Dir(path), 0o755)
		_ = os.WriteFile(path, nil, 0o644)
	}

	got, err := ListGoFiles(dir)
	want := []string{filepath.Join(dir, "a.go"), filepath.Join(dir, "sub", "c.go")}
	if err != nil || !slices.Equal(got, want) {
		t.Errorf("ListGoFiles = %v, %v", got, err)
	}
}

func TestContacts(t *testing.T) {
	path := filepath.Join(t.TempDir(), "kisiler.json")

	empty, err := LoadContacts(path)
	if err != nil || len(empty) != 0 {
		t.Errorf("dosya yokken boş liste bekleniyordu: %v, %v", empty, err)
	}

	if err := SaveContacts(path, map[string]string{"Ali": "05321234567"}); err != nil {
		t.Fatal(err)
	}
	got, err := LoadContacts(path)
	if err != nil || got["Ali"] != "05321234567" {
		t.Errorf("LoadContacts = %v, %v", got, err)
	}

	_ = os.WriteFile(path, []byte("{bozuk"), 0o644)
	if _, err := LoadContacts(path); err == nil {
		t.Error("bozuk dosyada hata bekleniyordu")
	}
}
