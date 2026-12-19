package step

import "time"

type UserSummary struct {
	ID        uint      `json:"id" gorm:"primarykey"`
	Username  string    `json:"username"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (UserSummary) TableName() string {
	return "users"
}

type Step struct {
	ID        uint      `json:"id" gorm:"primarykey"`
	IdUser    uint      `json:"id_user" gorm:"column:id_user"`
	Name      string    `json:"name"`
	Status    bool      `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	User *UserSummary `gorm:"foreignKey:id_user;references:id;" json:"user,omitempty"`
}

func (Step) TableName() string {
	return "steps"
}

type CreateStepRequest struct {
	IdUser uint   `json:"id_user"`
	Name   string `json:"name"`
	Status bool   `json:"status"`
}

type UpdateStepRequest struct {
	Name   *string `json:"name"`
	Status *bool   `json:"status"`
}

func (r *UpdateStepRequest) ToFields() map[string]any {
	fields := make(map[string]any, 2)
	if r.Name != nil {
		fields["name"] = *r.Name
	}
	if r.Status != nil {
		fields["status"] = *r.Status
	}
	return fields
}
