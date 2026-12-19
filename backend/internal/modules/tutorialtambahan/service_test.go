package tutorialtambahan_test

import (
	"testing"

	"krakit-backend/internal/modules/tutorialtambahan"
)

type stubRepo struct {
	adminCalled bool
	userCalled  bool
	lastUserID  uint
	created     *tutorialtambahan.TutorialTambahan
}

func (r *stubRepo) Create(item *tutorialtambahan.TutorialTambahan) error {
	r.created = item
	return nil
}

func (r *stubRepo) FindByTutorialID(tutorialID int) ([]tutorialtambahan.TutorialTambahan, error) {
	r.adminCalled = true
	return []tutorialtambahan.TutorialTambahan{{ID: 1, IdTutorial: uint(tutorialID), Name: "Doc", Link: "https://example.com"}}, nil
}

func (r *stubRepo) FindByUserAndTutorialID(userID uint, tutorialID int) ([]tutorialtambahan.TutorialTambahan, error) {
	r.userCalled = true
	r.lastUserID = userID
	if userID != 42 {
		return []tutorialtambahan.TutorialTambahan{}, nil
	}
	return []tutorialtambahan.TutorialTambahan{{ID: 1, IdTutorial: uint(tutorialID), Name: "Doc", Link: "https://example.com"}}, nil
}

func (r *stubRepo) FindByID(id int) (*tutorialtambahan.TutorialTambahan, error)   { return nil, nil }
func (r *stubRepo) FindAllWithTutorial() ([]tutorialtambahan.TutorialTambahan, error) { return nil, nil }
func (r *stubRepo) Delete(id int) error                                           { return nil }
func (r *stubRepo) Update(id uint, fields map[string]any) error                   { return nil }

func TestGetManyEnforcesOwnershipForClients(t *testing.T) {
	repo := &stubRepo{}
	svc := tutorialtambahan.NewService(repo)

	// Another user (ID 99) must not see user 42's tutorial resources
	if _, err := svc.GetMany(99, 10, "client"); err == nil {
		t.Fatal("expected 404 when client requests another user's tutorial resources")
	}
	if !repo.userCalled || repo.adminCalled || repo.lastUserID != 99 {
		t.Fatalf("expected user-scoped query for client, got userCalled=%v adminCalled=%v lastUserID=%d", repo.userCalled, repo.adminCalled, repo.lastUserID)
	}

	// Owner (ID 42) succeeds
	items, err := svc.GetMany(42, 10, "client")
	if err != nil || len(items) != 1 {
		t.Fatalf("expected owner to receive 1 item, got len=%d err=%v", len(items), err)
	}

	// Admin can view any tutorial's resources
	items, err = svc.GetMany(0, 10, "admin")
	if err != nil || len(items) != 1 || !repo.adminCalled {
		t.Fatalf("expected admin to use unrestricted lookup, got len=%d err=%v adminCalled=%v", len(items), err, repo.adminCalled)
	}
}

func TestLinkValidationRejectsUnsafeSchemes(t *testing.T) {
	repo := &stubRepo{}
	svc := tutorialtambahan.NewService(repo)

	unsafeLinks := []string{
		"javascript:alert(1)",
		"JAVASCRIPT:alert(1)",
		"data:text/html,<script>alert(1)</script>",
		"file:///etc/passwd",
		"not-a-url",
	}

	for _, link := range unsafeLinks {
		if err := svc.CreateOne(&tutorialtambahan.TutorialTambahan{
			IdTutorial: 1,
			Name:       "Unsafe",
			Link:       link,
		}); err == nil {
			t.Fatalf("expected CreateOne to reject unsafe link %q", link)
		}

		bad := link
		if err := svc.Update(1, &tutorialtambahan.UpdateTutorialTambahanRequest{Link: &bad}); err == nil {
			t.Fatalf("expected Update to reject unsafe link %q", link)
		}
	}

	if err := svc.CreateOne(&tutorialtambahan.TutorialTambahan{
		IdTutorial: 1,
		Name:       "Go Docs",
		Link:       "https://go.dev/doc/",
	}); err != nil {
		t.Fatalf("expected valid https URL to succeed, got %v", err)
	}
}
