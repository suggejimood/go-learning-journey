package structsmethods

import "time"

type BaseModel struct {
	ID        int
	CreatedAt time.Time
	UpdatedAt time.Time
}

func (b *BaseModel) Touch(now time.Time) {
	b.UpdatedAt = now
}
