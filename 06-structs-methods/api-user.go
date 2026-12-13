package structsmethods

type APIUser struct {
	ID       int      `json:"id"`
	Username string   `json:"username"`
	Email    string   `json:"email"`
	Phone    string   `json:"phone,omitempty"`
	Password string   `json:"-"`
	Roles    []string `json:"roles"`
	IsActive bool     `json:"is_active"`
}
