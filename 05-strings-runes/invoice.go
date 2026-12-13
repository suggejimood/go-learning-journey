package stringsrunes

import (
	"strings"
	"text/template"
)

type InvoiceItem struct {
	Name  string
	Qty   int
	Price float64
}

type Invoice struct {
	Customer string
	Items    []InvoiceItem
}

func (inv Invoice) Total() float64 {
	total := 0.0
	for _, it := range inv.Items {
		total += float64(it.Qty) * it.Price
	}
	return total
}

var invoiceTmpl = template.Must(template.New("invoice").Parse(
	`Müşteri: {{.Customer}}
{{if .Items}}{{range .Items}}- {{.Name}} x{{.Qty}}: {{printf "%.2f" .Price}} TL
{{end}}Toplam: {{printf "%.2f" .Total}} TL{{else}}Fatura kalemi yok.{{end}}`))

func RenderInvoice(inv Invoice) (string, error) {
	var b strings.Builder

	if err := invoiceTmpl.Execute(&b, inv); err != nil {
		return "", err
	}

	return b.String(), nil
}
