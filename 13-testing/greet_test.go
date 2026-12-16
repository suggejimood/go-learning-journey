package testlab

import "testing"

func TestGreet(t *testing.T) {
	got := Greet("Mehmet")
	want := "Merhaba, Mehmet!"

	if got != want {
		t.Errorf("Greet(%q) = %q, want %q", "Mehmet", got, want)
	}
}

func TestGreetTable(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{"normal isim", "Ayşe", "Merhaba, Ayşe!"},
		{"boşluklu isim", "  Ali  ", "Merhaba, Ali!"},
		{"boş isim", "", "Merhaba, misafir!"},
		{"sadece boşluk", "   ", "Merhaba, misafir!"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Greet(tt.input); got != tt.want {
				t.Errorf("Greet(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}
