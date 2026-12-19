package user

import "time"

type User struct {
	ID        uint      `json:"id" gorm:"primarykey"`
	Username  string    `json:"username"`
	Password  string    `json:"password"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (User) TableName() string {
	return "users"
}

type UpdateUserRequest struct {
	Username *string `json:"username"`
	Password *string `json:"password"`
}

func (r *UpdateUserRequest) ToFields() map[string]any {
	fields := make(map[string]any, 2)
	if r.Username != nil && *r.Username != "" {
		fields["username"] = *r.Username
	}
	if r.Password != nil && *r.Password != "" {
		fields["password"] = *r.Password
	}
	return fields
}
