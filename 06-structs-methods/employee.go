package structsmethods

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

type Employee struct {
	ID        int
	FirstName string
	LastName  string
	Position  string
	Salary    float64
	IsActive  bool
	JoinedAt  time.Time
}

func NewEmployee(id int, firstName, lastName, position string, salary float64, joinedAt time.Time) (*Employee, error) {
	firstName = strings.TrimSpace(firstName)
	lastName = strings.TrimSpace(lastName)

	if firstName == "" || lastName == "" {
		return nil, errors.New("ad ve soyad boş olamaz")
	}

	if salary < 0 {
		return nil, errors.New("maaş negatif olamaz")
	}

	return &Employee{
		ID:        id,
		FirstName: firstName,
		LastName:  lastName,
		Position:  position,
		Salary:    salary,
		IsActive:  true,
		JoinedAt:  joinedAt,
	}, nil
}

func (emp Employee) FullName() string {
	return fmt.Sprintf("%s %s", emp.FirstName, emp.LastName)
}

func (emp *Employee) Deactivate() {
	emp.IsActive = false
}

func (emp *Employee) Raise(percent float64) error {
	if percent < 0 {
		return errors.New("zam yüzdesi negatif olamaz")
	}

	emp.Salary = emp.Salary * (1 + percent/100)
	return nil
}
