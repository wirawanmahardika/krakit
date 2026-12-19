package model

import (
	"time"
)

type Tutorial struct {
	ID          uint      `json:"id" gorm:"primarykey"`
	IdStep      uint      `json:"id_step"`
	Name        string    `json:"name"`
	Thumbnail   string    `json:"thumbnail"`
	Video       string    `json:"video"`
	Description string    `json:"description"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`

	Step              *Step              `gorm:"foreignKey:id_step;references:id;" json:"step,omitempty"`
	TutorialTambahans []TutorialTambahan `json:"toturial_tambahans,omitempty" gorm:"foreignKey:id_tutorial;references:id;"`
}
