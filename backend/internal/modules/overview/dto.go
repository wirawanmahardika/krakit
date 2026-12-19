package overview

import "time"

type UserProfile struct {
	ID       uint   `json:"id"`
	Username string `json:"username"`
	Role     string `json:"role"`
}

type LearningStats struct {
	TotalSteps     int `json:"total_steps"`
	CompletedSteps int `json:"completed_steps"`
	PendingSteps   int `json:"pending_steps"`
	CompletionRate int `json:"completion_rate"`
	TotalTutorials int `json:"total_tutorials"`
	TotalResources int `json:"total_resources"`
}

type LearningTutorialItem struct {
	ID             uint      `json:"id"`
	IdStep         uint      `json:"id_step"`
	Name           string    `json:"name"`
	Thumbnail      string    `json:"thumbnail"`
	Description    string    `json:"description"`
	ResourcesCount int       `json:"resources_count"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

type LearningStepItem struct {
	ID        uint                   `json:"id"`
	IdUser    uint                   `json:"id_user"`
	Name      string                 `json:"name"`
	Status    bool                   `json:"status"`
	CreatedAt time.Time              `json:"created_at"`
	UpdatedAt time.Time              `json:"updated_at"`
	Tutorials []LearningTutorialItem `json:"tutorials"`
}

type LearningOverview struct {
	User  UserProfile        `json:"user"`
	Stats LearningStats      `json:"stats"`
	Steps []LearningStepItem `json:"steps"`
}

type AdminStats struct {
	TotalUsers     int64 `json:"total_users"`
	TotalSteps     int64 `json:"total_steps"`
	CompletedSteps int64 `json:"completed_steps"`
	PendingSteps   int64 `json:"pending_steps"`
	CompletionRate int   `json:"completion_rate"`
	TotalTutorials int64 `json:"total_tutorials"`
	TotalResources int64 `json:"total_resources"`
}

type AdminUserProgress struct {
	ID             uint      `json:"id"`
	Username       string    `json:"username"`
	TotalSteps     int       `json:"total_steps"`
	CompletedSteps int       `json:"completed_steps"`
	CompletionRate int       `json:"completion_rate"`
	CreatedAt      time.Time `json:"created_at"`
}

type AdminRecentStep struct {
	ID        uint      `json:"id"`
	Name      string    `json:"name"`
	Status    bool      `json:"status"`
	Username  string    `json:"username"`
	CreatedAt time.Time `json:"created_at"`
}

type AdminRecentTutorial struct {
	ID        uint      `json:"id"`
	IdStep    uint      `json:"id_step"`
	Name      string    `json:"name"`
	StepName  string    `json:"step_name"`
	CreatedAt time.Time `json:"created_at"`
}

type AdminDashboard struct {
	Stats           AdminStats            `json:"stats"`
	UserProgress    []AdminUserProgress   `json:"user_progress"`
	RecentSteps     []AdminRecentStep     `json:"recent_steps"`
	RecentTutorials []AdminRecentTutorial `json:"recent_tutorials"`
}
