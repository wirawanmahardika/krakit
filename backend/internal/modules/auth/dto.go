package auth

type LoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type Credentials struct {
	ID       uint   `gorm:"primarykey"`
	Username string
	Password string
}

func (Credentials) TableName() string {
	return "users"
}
