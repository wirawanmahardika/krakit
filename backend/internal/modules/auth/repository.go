package auth

import "gorm.io/gorm"

type Repository interface {
	FindByUsername(username string) (*Credentials, error)
}

type gormRepository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) Repository {
	return &gormRepository{db: db}
}

func (r *gormRepository) FindByUsername(username string) (*Credentials, error) {
	user := new(Credentials)
	if err := r.db.First(user, "username = ?", username).Error; err != nil {
		return nil, err
	}
	return user, nil
}
