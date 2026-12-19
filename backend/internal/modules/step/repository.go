package step

import "gorm.io/gorm"

type Repository interface {
	Create(step *Step) error
	FindByID(id int) (*Step, error)
	FindByUserAndID(userID uint, id int) (*Step, error)
	FindByUser(userID uint) ([]Step, error)
	FindAll(withUser bool) ([]Step, error)
	Delete(id int) error
	Update(id uint, fields map[string]any) error
}

type gormRepository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) Repository {
	return &gormRepository{db: db}
}

func (r *gormRepository) Create(step *Step) error {
	return r.db.Create(step).Error
}

func (r *gormRepository) FindByID(id int) (*Step, error) {
	s := new(Step)
	if err := r.db.Take(s, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return s, nil
}

func (r *gormRepository) FindByUserAndID(userID uint, id int) (*Step, error) {
	s := new(Step)
	if err := r.db.Take(s, "id_user = ? AND id = ?", userID, id).Error; err != nil {
		return nil, err
	}
	return s, nil
}

func (r *gormRepository) FindByUser(userID uint) ([]Step, error) {
	steps := []Step{}
	if err := r.db.
		Joins("JOIN users ON users.id = steps.id_user").
		Where("users.id = ?", userID).
		Find(&steps).Error; err != nil {
		return nil, err
	}
	return steps, nil
}

func (r *gormRepository) FindAll(withUser bool) ([]Step, error) {
	steps := []Step{}
	query := r.db
	if withUser {
		query = query.Preload("User")
	}
	if err := query.Find(&steps).Error; err != nil {
		return nil, err
	}
	return steps, nil
}

func (r *gormRepository) Delete(id int) error {
	return r.db.Delete(&Step{}, id).Error
}

func (r *gormRepository) Update(id uint, fields map[string]any) error {
	return r.db.Model(&Step{ID: id}).Updates(fields).Error
}
