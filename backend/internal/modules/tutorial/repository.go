package tutorial

import "gorm.io/gorm"

type Repository interface {
	Create(tutorial *Tutorial) error
	FindByID(id int) (*Tutorial, error)
	FindByUserAndID(userID uint, id int) (*Tutorial, error)
	FindByUser(userID uint, stepID int) ([]Tutorial, error)
	FindAllWithStep() ([]Tutorial, error)
	FindMediaByID(id int) (*Tutorial, error)
	Delete(id int) error
	Update(id int, tutorial *Tutorial) error
}

type gormRepository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) Repository {
	return &gormRepository{db: db}
}

func (r *gormRepository) Create(tutorial *Tutorial) error {
	return r.db.Create(tutorial).Error
}

func (r *gormRepository) FindByID(id int) (*Tutorial, error) {
	t := new(Tutorial)
	if err := r.db.Where("id = ?", id).Take(t).Error; err != nil {
		return nil, err
	}
	return t, nil
}

func (r *gormRepository) FindByUserAndID(userID uint, id int) (*Tutorial, error) {
	t := new(Tutorial)
	if err := r.db.
		Joins("JOIN steps on steps.id = tutorials.id_step").
		Where("steps.id_user = ? AND tutorials.id = ?", userID, id).
		Take(t).Error; err != nil {
		return nil, err
	}
	return t, nil
}

func (r *gormRepository) FindByUser(userID uint, stepID int) ([]Tutorial, error) {
	whereClause := "steps.id_user = ?"
	args := []any{userID}
	if stepID != -1 {
		whereClause += " AND steps.id = ?"
		args = append(args, stepID)
	}

	tutorials := []Tutorial{}
	if err := r.db.
		Joins("JOIN steps on steps.id = tutorials.id_step").
		Order("tutorials.created_at").
		Where(whereClause, args...).
		Find(&tutorials).Error; err != nil {
		return nil, err
	}

	return tutorials, nil
}

func (r *gormRepository) FindAllWithStep() ([]Tutorial, error) {
	var tutorials []Tutorial
	if err := r.db.Preload("Step").Find(&tutorials).Error; err != nil {
		return nil, err
	}
	return tutorials, nil
}

func (r *gormRepository) FindMediaByID(id int) (*Tutorial, error) {
	t := new(Tutorial)
	if err := r.db.Select("name", "thumbnail", "video").Take(t, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return t, nil
}

func (r *gormRepository) Delete(id int) error {
	return r.db.Delete(&Tutorial{}, id).Error
}

func (r *gormRepository) Update(id int, tutorial *Tutorial) error {
	return r.db.Model(&Tutorial{ID: uint(id)}).Updates(tutorial).Error
}
