package user

import "gorm.io/gorm"

type Repository interface {
	Create(user *User) error
	FindByID(id int) (*User, error)
	FindAll() ([]User, error)
	Delete(id int) error
	Update(id int, fields map[string]any) error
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
	return r.db.Delete(&User{}, id).Error
}

func (r *gormRepository) Update(id int, fields map[string]any) error {
	return r.db.Model(&User{}).Where("id = ?", id).Updates(fields).Error
}
