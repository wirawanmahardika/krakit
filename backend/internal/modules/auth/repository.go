package auth

import (
	"errors"
	"time"

	"gorm.io/gorm"
)

var (
	ErrRefreshTokenNotFound = errors.New("refresh token not found")
	ErrRefreshTokenReuse    = errors.New("refresh token already revoked or rotated")
)

type Repository interface {
	FindByUsername(username string) (*Credentials, error)
	UserExists(userID uint) (bool, error)
	CreateRefreshToken(rt *RefreshToken) error
	FindRefreshTokenByHash(tokenHash string) (*RefreshToken, error)
	RotateRefreshToken(oldID uint, replacedByJTI string, next *RefreshToken) error
	RevokeRefreshTokenByHash(tokenHash string) error
	RevokeTokenFamily(familyID string) error
}

type gormRepository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) Repository {
	return &gormRepository{db: db}
}

func (r *gormRepository) FindByUsername(username string) (*Credentials, error) {
	if r.db == nil {
		return nil, errors.New("database is not initialized")
	}
	user := new(Credentials)
	if err := r.db.First(user, "username = ?", username).Error; err != nil {
		return nil, err
	}
	return user, nil
}

func (r *gormRepository) UserExists(userID uint) (bool, error) {
	if r.db == nil {
		return false, errors.New("database is not initialized")
	}
	var count int64
	if err := r.db.Table("users").Where("id = ? AND deleted_at IS NULL", userID).Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}

func (r *gormRepository) CreateRefreshToken(rt *RefreshToken) error {
	if r.db == nil {
		return errors.New("database is not initialized")
	}
	return r.db.Create(rt).Error
}

func (r *gormRepository) FindRefreshTokenByHash(tokenHash string) (*RefreshToken, error) {
	if r.db == nil {
		return nil, errors.New("database is not initialized")
	}
	rt := new(RefreshToken)
	if err := r.db.Where("token_hash = ?", tokenHash).First(rt).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrRefreshTokenNotFound
		}
		return nil, err
	}
	return rt, nil
}

func (r *gormRepository) RotateRefreshToken(oldID uint, replacedByJTI string, next *RefreshToken) error {
	if r.db == nil {
		return errors.New("database is not initialized")
	}
	return r.db.Transaction(func(tx *gorm.DB) error {
		now := time.Now().UTC()
		res := tx.Model(&RefreshToken{}).
			Where("id = ? AND revoked_at IS NULL", oldID).
			Updates(map[string]any{
				"revoked_at":      now,
				"replaced_by_jti": replacedByJTI,
			})
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return ErrRefreshTokenReuse
		}
		return tx.Create(next).Error
	})
}

func (r *gormRepository) RevokeRefreshTokenByHash(tokenHash string) error {
	if r.db == nil {
		return errors.New("database is not initialized")
	}
	now := time.Now().UTC()
	return r.db.Model(&RefreshToken{}).
		Where("token_hash = ? AND revoked_at IS NULL", tokenHash).
		Update("revoked_at", now).Error
}

func (r *gormRepository) RevokeTokenFamily(familyID string) error {
	if r.db == nil {
		return errors.New("database is not initialized")
	}
	now := time.Now().UTC()
	return r.db.Model(&RefreshToken{}).
		Where("family_id = ? AND revoked_at IS NULL", familyID).
		Update("revoked_at", now).Error
}
