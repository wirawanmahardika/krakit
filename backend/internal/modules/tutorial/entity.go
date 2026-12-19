package tutorial

import "time"

type StepSummary struct {
	ID        uint      `json:"id" gorm:"primarykey"`
	IdUser    uint      `json:"id_user" gorm:"column:id_user"`
	Name      string    `json:"name"`
	Status    bool      `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (StepSummary) TableName() string {
	return "steps"
}

type Tutorial struct {
	ID          uint      `json:"id" form:"id" gorm:"primarykey"`
	IdStep      uint      `json:"id_step" form:"id_step" gorm:"column:id_step"`
	Name        string    `json:"name" form:"name"`
	Thumbnail   string    `json:"thumbnail" form:"thumbnail"`
	Video       string    `json:"video" form:"video"`
	Description string    `json:"description" form:"description"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`

	Step *StepSummary `gorm:"foreignKey:id_step;references:id;" json:"step,omitempty"`
}

func (Tutorial) TableName() string {
	return "tutorials"
}

type CreateTutorialRequest struct {
	IdStep      uint   `json:"id_step" form:"id_step"`
	Name        string `json:"name" form:"name"`
	Description string `json:"description" form:"description"`
}

type UpdateTutorialRequest struct {
	IdStep      uint   `json:"id_step" form:"id_step"`
	Name        string `json:"name" form:"name"`
	Description string `json:"description" form:"description"`
}
