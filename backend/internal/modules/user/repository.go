package user

import (
	"time"

	"gorm.io/gorm"
)

type Repository interface {
	Create(user *User) error
	FindByID(id int) (*User, error)
	FindAll() ([]User, error)
	Delete(id int) error
	Update(id int, fields map[string]any, revokeSessions bool) error
}

type gormRepository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) Repository {
	return &gormRepository{db: db}
}

func (r *gormRepository) Create(user *User) error {
	return r.db.Create(user).Error
}

func (r *gormRepository) FindByID(id int) (*User, error) {
	u := new(User)
	if err := r.db.Take(&u, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return u, nil
}

func (r *gormRepository) FindAll() ([]User, error) {
	var users []User
	if err := r.db.Order("id").Find(&users).Error; err != nil {
		return nil, err
	}
	return users, nil
}

func (r *gormRepository) Delete(id int) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		res := tx.Delete(&User{}, id)
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return gorm.ErrRecordNotFound
		}
		return revokeUserRefreshTokens(tx, id)
	})
}

func (r *gormRepository) Update(id int, fields map[string]any, revokeSessions bool) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		res := tx.Model(&User{}).Where("id = ?", id).Updates(fields)
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return gorm.ErrRecordNotFound
		}
		if revokeSessions {
			return revokeUserRefreshTokens(tx, id)
		}
		return nil
	})
}

func revokeUserRefreshTokens(tx *gorm.DB, userID int) error {
	now := time.Now().UTC()
	return tx.Table("refresh_tokens").
		Where("role = ? AND user_id = ? AND revoked_at IS NULL", "client", userID).
		Update("revoked_at", now).Error
}
