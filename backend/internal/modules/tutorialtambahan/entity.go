package tutorialtambahan

import "time"

type TutorialSummary struct {
	ID          uint      `json:"id" gorm:"primarykey"`
	IdStep      uint      `json:"id_step"`
	Name        string    `json:"name"`
	Thumbnail   string    `json:"thumbnail"`
	Video       string    `json:"video"`
	Description string    `json:"description"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (TutorialSummary) TableName() string {
	return "tutorials"
}

type TutorialTambahan struct {
	ID         uint      `json:"id" gorm:"primarykey"`
	IdTutorial uint      `json:"id_tutorial" gorm:"column:id_tutorial"`
	Name       string    `json:"name"`
	Link       string    `json:"link"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`

	Tutorial TutorialSummary `json:"tutorial" gorm:"foreignKey:id_tutorial;references:id"`
}

func (TutorialTambahan) TableName() string {
	return "tutorial_tambahans"
}

type CreateTutorialTambahanRequest struct {
	IdTutorial uint   `json:"id_tutorial"`
	Name       string `json:"name"`
	Link       string `json:"link"`
}

type UpdateTutorialTambahanRequest struct {
	Name *string `json:"name"`
	Link *string `json:"link"`
}

func (r *UpdateTutorialTambahanRequest) ToFields() map[string]any {
	fields := make(map[string]any, 2)
	if r.Name != nil {
		fields["name"] = *r.Name
	}
	if r.Link != nil {
		fields["link"] = *r.Link
	}
	return fields
}
