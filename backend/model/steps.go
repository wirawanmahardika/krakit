package model

import (
	"time"
)

type Step struct {
	ID        uint      `json:"id" gorm:"primarykey"`
	IdUser    uint      `json:"id_user" gorm:"primarykey"`
	Name      string    `json:"name"`
	Status    bool      `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	User      *User      `gorm:"foreignKey:id_user;references:id;" json:"user,omitempty"`
	Tutorials []Tutorial `gorm:"foreignKey:id_step;references:id;" json:"tutorials,omitempty"`
}
