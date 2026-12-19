package tutorialtambahan

import "gorm.io/gorm"

type Repository interface {
	Create(item *TutorialTambahan) error
	FindByTutorialID(tutorialID int) ([]TutorialTambahan, error)
	FindByUserAndTutorialID(userID uint, tutorialID int) ([]TutorialTambahan, error)
	FindByID(id int) (*TutorialTambahan, error)
	FindAllWithTutorial() ([]TutorialTambahan, error)
	Delete(id int) error
	Update(id uint, fields map[string]any) error
}

type gormRepository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) Repository {
	return &gormRepository{db: db}
}

func (r *gormRepository) Create(item *TutorialTambahan) error {
	return r.db.Create(item).Error
}

func (r *gormRepository) FindByTutorialID(tutorialID int) ([]TutorialTambahan, error) {
	items := []TutorialTambahan{}
	if err := r.db.
		Where("id_tutorial = ?", tutorialID).
		Order("tutorial_tambahans.created_at").
		Find(&items).Error; err != nil {
		return nil, err
	}
	return items, nil
}

func (r *gormRepository) FindByUserAndTutorialID(userID uint, tutorialID int) ([]TutorialTambahan, error) {
	items := []TutorialTambahan{}
	if err := r.db.
		Joins("JOIN tutorials ON tutorials.id = tutorial_tambahans.id_tutorial").
		Joins("JOIN steps ON steps.id = tutorials.id_step").
		Where("steps.id_user = ? AND tutorial_tambahans.id_tutorial = ?", userID, tutorialID).
		Order("tutorial_tambahans.created_at").
		Find(&items).Error; err != nil {
		return nil, err
	}
	return items, nil
}

func (r *gormRepository) FindByID(id int) (*TutorialTambahan, error) {
	item := new(TutorialTambahan)
	if err := r.db.Take(&item, "tutorial_tambahans.id = ?", id).Error; err != nil {
		return nil, err
	}
	return item, nil
}

func (r *gormRepository) FindAllWithTutorial() ([]TutorialTambahan, error) {
	items := []TutorialTambahan{}
	if err := r.db.Preload("Tutorial").Find(&items).Error; err != nil {
		return nil, err
	}
	return items, nil
}

func (r *gormRepository) Delete(id int) error {
	res := r.db.Delete(&TutorialTambahan{}, id)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

func (r *gormRepository) Update(id uint, fields map[string]any) error {
	res := r.db.Model(&TutorialTambahan{ID: id}).Updates(fields)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}
