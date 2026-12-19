package model

import (
	"time"
)

type TutorialTambahan struct {
	ID         uint      `json:"id" gorm:"primarykey"`
	IdTutorial uint      `json:"id_tutorial" gorm:"primarykey"`
	Name       string    `json:"name"`
	Link       string    `json:"link"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`

	Tutorial Tutorial `json:"tutorial" gorm:"foreignKey:id_tutorial;references:id"`
}
