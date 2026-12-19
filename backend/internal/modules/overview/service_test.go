package overview

import (
	"context"
	"testing"
	"time"
)

type stubRepo struct {
	steps     []stepRow
	tutorials []tutorialRow
	resources map[uint]int
}

func (r *stubRepo) FindStepsByUser(userID uint) ([]stepRow, error) {
	return r.steps, nil
}

func (r *stubRepo) FindTutorialsByStepIDs(stepIDs []uint) ([]tutorialRow, error) {
	return r.tutorials, nil
}

func (r *stubRepo) CountResourcesByTutorialIDs(tutorialIDs []uint) (map[uint]int, error) {
	return r.resources, nil
}

func (r *stubRepo) CountAdminStats() (AdminStats, error) {
	return AdminStats{TotalUsers: 2, TotalSteps: 4, CompletedSteps: 2, PendingSteps: 2, CompletionRate: 50}, nil
}

func (r *stubRepo) FindUsersWithProgress(limit int) ([]AdminUserProgress, error) {
	return []AdminUserProgress{}, nil
}

func (r *stubRepo) FindRecentSteps(limit int) ([]AdminRecentStep, error) {
	return []AdminRecentStep{}, nil
}

func (r *stubRepo) FindRecentTutorials(limit int) ([]AdminRecentTutorial, error) {
	return []AdminRecentTutorial{}, nil
}

type stubStorage struct{}

func (s *stubStorage) Upload(ctx context.Context, path string, data []byte) error { return nil }
func (s *stubStorage) Delete(ctx context.Context, path string) error              { return nil }
func (s *stubStorage) Close() error                                               { return nil }
func (s *stubStorage) GetPresignedUrl(ctx context.Context, path string, expiry time.Duration) (string, error) {
	return "https://cdn.krakit.dev/" + path, nil
}

func TestGetLearningOverview(t *testing.T) {
	now := time.Now().UTC()
	repo := &stubRepo{
		steps: []stepRow{
			{ID: 1, IdUser: 7, Name: "Setup", Status: true, CreatedAt: now, UpdatedAt: now},
			{ID: 2, IdUser: 7, Name: "Auth", Status: false, CreatedAt: now, UpdatedAt: now},
		},
		tutorials: []tutorialRow{
			{ID: 10, IdStep: 1, Name: "Init Repo", Thumbnail: "thumb/init.png", Description: "Desc", CreatedAt: now, UpdatedAt: now},
		},
		resources: map[uint]int{10: 3},
	}

	svc := NewService(repo, &stubStorage{})
	res, err := svc.GetLearningOverview(context.Background(), UserProfile{ID: 7, Username: "budi", Role: "client"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if res.Stats.TotalSteps != 2 || res.Stats.CompletedSteps != 1 || res.Stats.CompletionRate != 50 {
		t.Fatalf("unexpected stats: %+v", res.Stats)
	}
	if res.Stats.TotalTutorials != 1 || res.Stats.TotalResources != 3 {
		t.Fatalf("unexpected tutorial/resource stats: %+v", res.Stats)
	}
	if len(res.Steps) != 2 || len(res.Steps[0].Tutorials) != 1 || len(res.Steps[1].Tutorials) != 0 {
		t.Fatalf("unexpected steps grouping: %+v", res.Steps)
	}
	if res.Steps[0].Tutorials[0].Thumbnail != "https://cdn.krakit.dev/thumb/init.png" {
		t.Fatalf("expected presigned thumbnail url, got %q", res.Steps[0].Tutorials[0].Thumbnail)
	}
}
