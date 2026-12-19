package overview

import (
	"context"
	"time"

	"krakit-backend/internal/platform/storage"

	"golang.org/x/sync/errgroup"
)

const presignConcurrencyLimit = 8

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

	// Count resources and presign thumbnail URLs concurrently.
	resolvedThumbs := make([]string, len(tutorials))
	for i, t := range tutorials {
		resolvedThumbs[i] = t.Thumbnail
	}

	var resourceCounts map[uint]int
	g, gctx := errgroup.WithContext(ctx)

	g.Go(func() error {
		var countErr error
		resourceCounts, countErr = s.repo.CountResourcesByTutorialIDs(tutorialIDs)
		return countErr
	})

	if s.storage != nil && len(tutorials) > 0 {
		g.Go(func() error {
			pg, pctx := errgroup.WithContext(gctx)
			pg.SetLimit(presignConcurrencyLimit)
			for i, t := range tutorials {
				if t.Thumbnail == "" {
					continue
				}
				idx := i
				key := t.Thumbnail
				pg.Go(func() error {
					resolved, signErr := s.storage.GetPresignedUrl(pctx, key, 5*time.Minute)
					if signErr != nil {
						return signErr
					}
					resolvedThumbs[idx] = resolved
					return nil
				})
			}
			return pg.Wait()
		})
	}

	if err := g.Wait(); err != nil {
		return nil, err
	}

	tutorialsByStep := make(map[uint][]LearningTutorialItem, len(steps))
	totalResources := 0
	for i, t := range tutorials {
		resCount := resourceCounts[t.ID]
		totalResources += resCount

		tutorialsByStep[t.IdStep] = append(tutorialsByStep[t.IdStep], LearningTutorialItem{
			ID:             t.ID,
			IdStep:         t.IdStep,
			Name:           t.Name,
			Thumbnail:      resolvedThumbs[i],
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
	var (
		stats           AdminStats
		userProgress    []AdminUserProgress
		recentSteps     []AdminRecentStep
		recentTutorials []AdminRecentTutorial
	)

	var g errgroup.Group
	g.Go(func() error {
		var err error
		stats, err = s.repo.CountAdminStats()
		return err
	})
	g.Go(func() error {
		var err error
		userProgress, err = s.repo.FindUsersWithProgress(8)
		return err
	})
	g.Go(func() error {
		var err error
		recentSteps, err = s.repo.FindRecentSteps(6)
		return err
	})
	g.Go(func() error {
		var err error
		recentTutorials, err = s.repo.FindRecentTutorials(6)
		return err
	})

	if err := g.Wait(); err != nil {
		return nil, err
	}

	return &AdminDashboard{
		Stats:           stats,
		UserProgress:    userProgress,
		RecentSteps:     recentSteps,
		RecentTutorials: recentTutorials,
	}, nil
}
