package overview

import (
	"time"

	"gorm.io/gorm"
)

type stepRow struct {
	ID        uint
	IdUser    uint
	Name      string
	Status    bool
	CreatedAt time.Time
	UpdatedAt time.Time
}

type tutorialRow struct {
	ID          uint
	IdStep      uint
	Name        string
	Thumbnail   string
	Description string
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

type resourceCountRow struct {
	IdTutorial uint
	Count      int
}

type userRow struct {
	ID        uint
	Username  string
	CreatedAt time.Time
}

type Repository interface {
	FindStepsByUser(userID uint) ([]stepRow, error)
	FindTutorialsByStepIDs(stepIDs []uint) ([]tutorialRow, error)
	CountResourcesByTutorialIDs(tutorialIDs []uint) (map[uint]int, error)

	CountAdminStats() (AdminStats, error)
	FindUsersWithProgress(limit int) ([]AdminUserProgress, error)
	FindRecentSteps(limit int) ([]AdminRecentStep, error)
	FindRecentTutorials(limit int) ([]AdminRecentTutorial, error)
}

type gormRepository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) Repository {
	return &gormRepository{db: db}
}

func (r *gormRepository) FindStepsByUser(userID uint) ([]stepRow, error) {
	rows := []stepRow{}
	if err := r.db.
		Table("steps").
		Select("id, id_user, name, status, created_at, updated_at").
		Where("id_user = ?", userID).
		Order("created_at ASC, id ASC").
		Scan(&rows).Error; err != nil {
		return nil, err
	}
	return rows, nil
}

func (r *gormRepository) FindTutorialsByStepIDs(stepIDs []uint) ([]tutorialRow, error) {
	if len(stepIDs) == 0 {
		return []tutorialRow{}, nil
	}
	rows := []tutorialRow{}
	if err := r.db.
		Table("tutorials").
		Select("id, id_step, name, thumbnail, description, created_at, updated_at").
		Where("id_step IN ?", stepIDs).
		Order("created_at ASC, id ASC").
		Scan(&rows).Error; err != nil {
		return nil, err
	}
	return rows, nil
}

func (r *gormRepository) CountResourcesByTutorialIDs(tutorialIDs []uint) (map[uint]int, error) {
	counts := make(map[uint]int, len(tutorialIDs))
	if len(tutorialIDs) == 0 {
		return counts, nil
	}
	rows := []resourceCountRow{}
	if err := r.db.
		Table("tutorial_tambahans").
		Select("id_tutorial, COUNT(*) AS count").
		Where("id_tutorial IN ?", tutorialIDs).
		Group("id_tutorial").
		Scan(&rows).Error; err != nil {
		return nil, err
	}
	for _, row := range rows {
		counts[row.IdTutorial] = row.Count
	}
	return counts, nil
}

func (r *gormRepository) CountAdminStats() (AdminStats, error) {
	var row struct {
		TotalUsers     int64
		TotalSteps     int64
		CompletedSteps int64
		TotalTutorials int64
		TotalResources int64
	}

	const query = `
		WITH step_stats AS (
			SELECT COUNT(*) AS total_steps,
			       COUNT(*) FILTER (WHERE status = true) AS completed_steps
			FROM steps
		)
		SELECT
			(SELECT COUNT(*) FROM users WHERE deleted_at IS NULL) AS total_users,
			step_stats.total_steps,
			step_stats.completed_steps,
			(SELECT COUNT(*) FROM tutorials) AS total_tutorials,
			(SELECT COUNT(*) FROM tutorial_tambahans) AS total_resources
		FROM step_stats
	`
	if err := r.db.Raw(query).Scan(&row).Error; err != nil {
		return AdminStats{}, err
	}

	stats := AdminStats{
		TotalUsers:     row.TotalUsers,
		TotalSteps:     row.TotalSteps,
		CompletedSteps: row.CompletedSteps,
		PendingSteps:   row.TotalSteps - row.CompletedSteps,
		TotalTutorials: row.TotalTutorials,
		TotalResources: row.TotalResources,
	}
	if stats.TotalSteps > 0 {
		stats.CompletionRate = int((stats.CompletedSteps * 100) / stats.TotalSteps)
	}
	return stats, nil
}

func (r *gormRepository) FindUsersWithProgress(limit int) ([]AdminUserProgress, error) {
	users := []userRow{}
	if err := r.db.
		Table("users").
		Select("id, username, created_at").
		Where("deleted_at IS NULL").
		Order("created_at DESC, id DESC").
		Limit(limit).
		Scan(&users).Error; err != nil {
		return nil, err
	}

	if len(users) == 0 {
		return []AdminUserProgress{}, nil
	}

	userIDs := make([]uint, 0, len(users))
	for _, u := range users {
		userIDs = append(userIDs, u.ID)
	}

	type stepAgg struct {
		IdUser         uint
		TotalSteps     int
		CompletedSteps int
	}
	aggs := []stepAgg{}
	if err := r.db.
		Table("steps").
		Select("id_user, COUNT(*) AS total_steps, SUM(CASE WHEN status THEN 1 ELSE 0 END) AS completed_steps").
		Where("id_user IN ?", userIDs).
		Group("id_user").
		Scan(&aggs).Error; err != nil {
		return nil, err
	}

	aggMap := make(map[uint]stepAgg, len(aggs))
	for _, a := range aggs {
		aggMap[a.IdUser] = a
	}

	result := make([]AdminUserProgress, 0, len(users))
	for _, u := range users {
		a := aggMap[u.ID]
		rate := 0
		if a.TotalSteps > 0 {
			rate = (a.CompletedSteps * 100) / a.TotalSteps
		}
		result = append(result, AdminUserProgress{
			ID:             u.ID,
			Username:       u.Username,
			TotalSteps:     a.TotalSteps,
			CompletedSteps: a.CompletedSteps,
			CompletionRate: rate,
			CreatedAt:      u.CreatedAt,
		})
	}

	return result, nil
}

func (r *gormRepository) FindRecentSteps(limit int) ([]AdminRecentStep, error) {
	rows := []AdminRecentStep{}
	if err := r.db.
		Table("steps").
		Select("steps.id, steps.name, steps.status, COALESCE(users.username, '-') AS username, steps.created_at").
		Joins("LEFT JOIN users ON users.id = steps.id_user").
		Order("steps.created_at DESC, steps.id DESC").
		Limit(limit).
		Scan(&rows).Error; err != nil {
		return nil, err
	}
	return rows, nil
}

func (r *gormRepository) FindRecentTutorials(limit int) ([]AdminRecentTutorial, error) {
	rows := []AdminRecentTutorial{}
	if err := r.db.
		Table("tutorials").
		Select("tutorials.id, tutorials.id_step, tutorials.name, COALESCE(steps.name, '-') AS step_name, tutorials.created_at").
		Joins("LEFT JOIN steps ON steps.id = tutorials.id_step").
		Order("tutorials.created_at DESC, tutorials.id DESC").
		Limit(limit).
		Scan(&rows).Error; err != nil {
		return nil, err
	}
	return rows, nil
}
