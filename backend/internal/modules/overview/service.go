package overview

import (
	"context"
	"time"

	"krakit-backend/internal/platform/storage"
)

type Service interface {
	GetLearningOverview(ctx context.Context, user UserProfile) (*LearningOverview, error)
	GetAdminDashboard() (*AdminDashboard, error)
}

type service struct {
	repo    Repository
	storage storage.BlobStorage
}

func NewService(repo Repository, blobStorage storage.BlobStorage) Service {
	return &service{
		repo:    repo,
		storage: blobStorage,
	}
}

func (s *service) GetLearningOverview(ctx context.Context, user UserProfile) (*LearningOverview, error) {
	steps, err := s.repo.FindStepsByUser(user.ID)
	if err != nil {
		return nil, err
	}

	stepIDs := make([]uint, 0, len(steps))
	completedSteps := 0
	for _, st := range steps {
		stepIDs = append(stepIDs, st.ID)
		if st.Status {
			completedSteps++
		}
	}

	tutorials, err := s.repo.FindTutorialsByStepIDs(stepIDs)
	if err != nil {
		return nil, err
	}

	tutorialIDs := make([]uint, 0, len(tutorials))
	for _, t := range tutorials {
		tutorialIDs = append(tutorialIDs, t.ID)
	}

	resourceCounts, err := s.repo.CountResourcesByTutorialIDs(tutorialIDs)
	if err != nil {
		return nil, err
	}

	tutorialsByStep := make(map[uint][]LearningTutorialItem, len(steps))
	totalResources := 0
	for _, t := range tutorials {
		thumbURL := t.Thumbnail
		if s.storage != nil && thumbURL != "" {
			resolved, err := s.storage.GetPresignedUrl(ctx, thumbURL, time.Minute*5)
			if err != nil {
				return nil, err
			}
			thumbURL = resolved
		}
		resCount := resourceCounts[t.ID]
		totalResources += resCount

		tutorialsByStep[t.IdStep] = append(tutorialsByStep[t.IdStep], LearningTutorialItem{
			ID:             t.ID,
			IdStep:         t.IdStep,
			Name:           t.Name,
			Thumbnail:      thumbURL,
			Description:    t.Description,
			ResourcesCount: resCount,
			CreatedAt:      t.CreatedAt,
			UpdatedAt:      t.UpdatedAt,
		})
	}

	stepItems := make([]LearningStepItem, 0, len(steps))
	for _, st := range steps {
		stepTutorials := tutorialsByStep[st.ID]
		if stepTutorials == nil {
			stepTutorials = []LearningTutorialItem{}
		}
		stepItems = append(stepItems, LearningStepItem{
			ID:        st.ID,
			IdUser:    st.IdUser,
			Name:      st.Name,
			Status:    st.Status,
			CreatedAt: st.CreatedAt,
			UpdatedAt: st.UpdatedAt,
			Tutorials: stepTutorials,
		})
	}

	completionRate := 0
	if len(steps) > 0 {
		completionRate = (completedSteps * 100) / len(steps)
	}

	return &LearningOverview{
		User: user,
		Stats: LearningStats{
			TotalSteps:     len(steps),
			CompletedSteps: completedSteps,
			PendingSteps:   len(steps) - completedSteps,
			CompletionRate: completionRate,
			TotalTutorials: len(tutorials),
			TotalResources: totalResources,
		},
		Steps: stepItems,
	}, nil
}

func (s *service) GetAdminDashboard() (*AdminDashboard, error) {
	stats, err := s.repo.CountAdminStats()
	if err != nil {
		return nil, err
	}

	userProgress, err := s.repo.FindUsersWithProgress(8)
	if err != nil {
		return nil, err
	}

	recentSteps, err := s.repo.FindRecentSteps(6)
	if err != nil {
		return nil, err
	}

	recentTutorials, err := s.repo.FindRecentTutorials(6)
	if err != nil {
		return nil, err
	}

	return &AdminDashboard{
		Stats:           stats,
		UserProgress:    userProgress,
		RecentSteps:     recentSteps,
		RecentTutorials: recentTutorials,
	}, nil
}
