package tutorialtambahan

import "gorm.io/gorm"

type Repository interface {
	Create(item *TutorialTambahan) error
	FindByTutorialID(tutorialID int) ([]TutorialTambahan, error)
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
	return r.db.Delete(&TutorialTambahan{}, id).Error
}

func (r *gormRepository) Update(id uint, fields map[string]any) error {
	return r.db.Model(&TutorialTambahan{ID: id}).Updates(fields).Error
}
