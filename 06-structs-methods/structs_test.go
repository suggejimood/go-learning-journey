package structsmethods

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

var joined = time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)

func TestNewEmployee(t *testing.T) {
	tests := []struct {
		name                string
		first, last         string
		salary              float64
		wantErr             bool
		wantFirst, wantFull string
	}{
		{"geçerli", " Mehmet ", "Tan", 1000, false, "Mehmet", "Mehmet Tan"},
		{"boş ad", "   ", "Tan", 1000, true, "", ""},
		{"negatif maaş", "Ali", "Veli", -5, true, "", ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e, err := NewEmployee(1, tt.first, tt.last, "Dev", tt.salary, joined)
			if (err != nil) != tt.wantErr {
				t.Fatalf("err = %v, wantErr %v", err, tt.wantErr)
			}
			if err != nil {
				return
			}
			if e.FirstName != tt.wantFirst || e.FullName() != tt.wantFull || !e.IsActive {
				t.Errorf("employee = %+v", *e)
			}
		})
	}
}

func TestEmployeeMethods(t *testing.T) {
	e, _ := NewEmployee(1, "Mehmet", "Tan", "Dev", 1000, joined)

	if err := e.Raise(10); err != nil || e.Salary != 1100 {
		t.Errorf("Raise(10): salary = %v, err = %v", e.Salary, err)
	}
	if err := e.Raise(-5); err == nil || e.Salary != 1100 {
		t.Errorf("Raise(-5) hata vermeli ve maaşı değiştirmemeli")
	}

	e.Deactivate()
	if e.IsActive {
		t.Error("Deactivate sonrası IsActive false olmalı")
	}
}

func TestAddress(t *testing.T) {
	if got := (Address{}).FullAddress(); got != "Adres yok" {
		t.Errorf("boş adres = %q", got)
	}

	a := Address{City: "Ankara", District: "Çankaya", Street: "Atatürk Blv. 1"}
	c := Customer{ShippingAddress: a}
	if got := c.ShippingLabel(); got != "Atatürk Blv. 1 Çankaya / Ankara" {
		t.Errorf("ShippingLabel = %q", got)
	}
}

func TestEmbedding(t *testing.T) {
	p := Product{Name: "Çay"}
	p.ID = 7
	p.Touch(joined)

	if p.BaseModel.ID != 7 || !p.UpdatedAt.Equal(joined) {
		t.Errorf("promoted alanlar çalışmıyor: %+v", p)
	}
}

func TestSamePoint(t *testing.T) {
	if !SamePoint(Point{1, 2}, Point{1, 2}) || SamePoint(Point{1, 2}, Point{2, 1}) {
		t.Error("SamePoint yanlış")
	}
}

func TestAPIUserJSON(t *testing.T) {
	data, err := json.Marshal(APIUser{ID: 1, Username: "mehmet", Password: "gizli", IsActive: true})
	if err != nil {
		t.Fatal(err)
	}

	s := string(data)
	if strings.Contains(s, "gizli") || strings.Contains(s, "phone") {
		t.Errorf("şifre ve boş telefon JSON'da olmamalı: %s", s)
	}
	if !strings.Contains(s, `"is_active":true`) {
		t.Errorf("json tag'i uygulanmamış: %s", s)
	}
}
