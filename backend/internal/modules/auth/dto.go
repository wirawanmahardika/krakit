package auth

import "time"

type LoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type TokenPair struct {
	AccessToken  string
	RefreshToken string
	Role         string
	ExpiresIn    int64
}

type Credentials struct {
	ID       uint   `gorm:"primarykey"`
	Username string
	Password string
}

func (Credentials) TableName() string {
	return "users"
}

type RefreshToken struct {
	ID            uint       `gorm:"primarykey"`
	TokenHash     string     `gorm:"column:token_hash;size:64;not null;uniqueIndex"`
	JTI           string     `gorm:"column:jti;size:64;not null;uniqueIndex"`
	FamilyID      string     `gorm:"column:family_id;size:64;not null;index"`
	UserID        uint       `gorm:"column:user_id;not null;default:0"`
	Username      string     `gorm:"column:username;size:100;not null"`
	Role          string     `gorm:"column:role;size:32;not null"`
	ExpiresAt     time.Time  `gorm:"column:expires_at;not null"`
	RevokedAt     *time.Time `gorm:"column:revoked_at"`
	ReplacedByJTI *string    `gorm:"column:replaced_by_jti;size:64"`
	CreatedAt     time.Time  `gorm:"column:created_at;autoCreateTime"`
}

func (RefreshToken) TableName() string {
	return "refresh_tokens"
}
