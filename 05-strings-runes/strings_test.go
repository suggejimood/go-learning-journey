package stringsrunes

import (
	"slices"
	"testing"
	"unicode/utf8"
)

func TestRuneInfo(t *testing.T) {
	if b, r := RuneInfo("ışık"); b != 7 || r != 4 {
		t.Errorf("RuneInfo(ışık) = %d, %d", b, r)
	}
}

func TestReverseAndPalindrome(t *testing.T) {
	if got := ReverseString("çiçek"); got != "keçiç" {
		t.Errorf("ReverseString = %q", got)
	}
	if !IsPalindrome("Ey Edip Adanada pide ye") || IsPalindrome("golang") {
		t.Error("IsPalindrome yanlış")
	}
}

func TestJoin(t *testing.T) {
	v := []string{"a", "b", "c"}
	if JoinCSVPlus(v) != "a,b,c" || JoinCSVBuilder(v) != "a,b,c" {
		t.Error("JoinCSV yanlış")
	}
}

func TestToUpperTR(t *testing.T) {
	if got := ToUpperTR("istanbul ılık"); got != "İSTANBUL ILIK" {
		t.Errorf("ToUpperTR = %q", got)
	}
}

func TestParseKeyValue(t *testing.T) {
	tests := []struct {
		line       string
		key, value string
		wantErr    bool
	}{
		{"PORT=8080", "PORT", "8080", false},
		{" A = b ", "A", "b", false},
		{"PORT", "", "", true},
		{"=x", "", "", true},
	}

	for _, tt := range tests {
		k, v, err := ParseKeyValue(tt.line)
		if (err != nil) != tt.wantErr || k != tt.key || v != tt.value {
			t.Errorf("ParseKeyValue(%q) = %q, %q, %v", tt.line, k, v, err)
		}
	}
}

func TestValidation(t *testing.T) {
	phones := map[string]bool{
		"+905321234567":  true,
		"0532 123 45 67": true,
		"0212 123 45 67": false,
		"12345":          false,
	}
	for p, want := range phones {
		if got := IsValidTRPhone(p); got != want {
			t.Errorf("IsValidTRPhone(%q) = %v, want %v", p, got, want)
		}
	}

	if !IsValidEmail("a@b.com") || IsValidEmail("yok@") {
		t.Error("IsValidEmail yanlış")
	}

	got := FindProductCodes("P123, X342 ve AB12 ile p999 var; Z1000 değil.")
	if !slices.Equal(got, []string{"P123", "X342"}) {
		t.Errorf("FindProductCodes = %v", got)
	}
}

func TestParseEnv(t *testing.T) {
	env, err := ParseEnv("# yorum\nPORT=8080\nNAME=\"Go # App\"\nTOKEN=abc # inline\n")
	if err != nil {
		t.Fatalf("ParseEnv hata: %v", err)
	}
	if env["PORT"] != "8080" || env["NAME"] != "Go # App" || env["TOKEN"] != "abc" {
		t.Errorf("ParseEnv = %q", env)
	}
	if GetInt(env, "PORT", 1) != 8080 || GetInt(env, "YOK", 3000) != 3000 {
		t.Error("GetInt yanlış")
	}
	if _, err := ParseEnv("A=1\nBOZUK\n"); err == nil {
		t.Error("bozuk satırda hata bekleniyordu")
	}
}

func TestCipherAndSlug(t *testing.T) {
	msg := "Merhaba Dünya"
	if got := Caesar(Caesar(msg, 3), -3); got != msg {
		t.Errorf("Caesar geri çözülemedi: %q", got)
	}
	if got := Slugify("Çığ Şöyle Üzgün!"); got != "cig-soyle-uzgun" {
		t.Errorf("Slugify = %q", got)
	}
}

func FuzzReverseString(f *testing.F) {
	for _, seed := range []string{"", "go", "çiçek", "Go🚀"} {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, s string) {
		if !utf8.ValidString(s) {
			t.Skip()
		}

		rev := ReverseString(s)
		if ReverseString(rev) != s {
			t.Errorf("iki kez ters çevirince orijinal elde edilmedi: %q", s)
		}
		if utf8.RuneCountInString(rev) != utf8.RuneCountInString(s) {
			t.Errorf("rune sayısı değişti: %q", s)
		}
	})
}
