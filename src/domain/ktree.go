package domain

import (
	"time"

	"github.com/google/uuid"
)

type KTree struct {
	ID        uuid.UUID `json:"id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func NewKTree(name string) *KTree {
	return &KTree{
		ID:        uuid.New(),
		Name:      name,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
}

func (t *KTree) Touch() {
	t.UpdatedAt = time.Now()
}
