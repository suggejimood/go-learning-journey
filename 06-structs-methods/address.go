package structsmethods

import "fmt"

type Address struct {
	ID       int
	City     string
	District string
	Street   string
}

func (adr Address) FullAddress() string {
	if adr.City == "" && adr.District == "" && adr.Street == "" {
		return "Adres yok"
	}

	return fmt.Sprintf("%s %s / %s", adr.Street, adr.District, adr.City)
}

type Customer struct {
	ID              string
	FirstName       string
	LastName        string
	Email           string
	BillingAddress  Address
	ShippingAddress Address
}

func (c Customer) ShippingLabel() string {
	return c.ShippingAddress.FullAddress()
}
