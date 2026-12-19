package user_test

import (
	"encoding/json"
	"strings"
	"testing"

	"krakit-backend/internal/modules/user"

	"golang.org/x/crypto/bcrypt"
)

type stubUserRepo struct {
	created       *user.User
	updatedFields map[string]any
	revokedOnUpd  bool
}

func (r *stubUserRepo) Create(u *user.User) error {
	r.created = u
	return nil
}

func (r *stubUserRepo) FindByID(id int) (*user.User, error) { return r.created, nil }
func (r *stubUserRepo) FindAll() ([]user.User, error)       { return []user.User{*r.created}, nil }
func (r *stubUserRepo) Delete(id int) error                 { return nil }

func (r *stubUserRepo) Update(id int, fields map[string]any, revokeSessions bool) error {
	r.updatedFields = fields
	r.revokedOnUpd = revokeSessions
	return nil
}

func TestCreateUserHashesPasswordAndOmitsFromJSON(t *testing.T) {
	repo := &stubUserRepo{}
	svc := user.NewService(repo)

	if err := svc.CreateUser(&user.CreateUserRequest{
		Username: "alice",
		Password: "super-secret-password",
	}); err != nil {
		t.Fatalf("CreateUser failed: %v", err)
	}

	if repo.created == nil {
		t.Fatal("expected user to be persisted")
	}
	if repo.created.Password == "super-secret-password" {
		t.Fatal("password must not be stored in plaintext")
	}
	if err := bcrypt.CompareHashAndPassword([]byte(repo.created.Password), []byte("super-secret-password")); err != nil {
		t.Fatalf("stored password is not a valid bcrypt hash: %v", err)
	}

	encoded, err := json.Marshal(repo.created)
	if err != nil {
		t.Fatalf("json.Marshal failed: %v", err)
	}
	if strings.Contains(string(encoded), "password") || strings.Contains(string(encoded), "$2a$") {
		t.Fatalf("serialized user JSON must not expose password field: %s", string(encoded))
	}
}

func TestUpdateUserPasswordHashesAndRevokesSessions(t *testing.T) {
	repo := &stubUserRepo{}
	svc := user.NewService(repo)

	newPass := "new-password-123"
	if err := svc.Update(1, &user.UpdateUserRequest{Password: &newPass}); err != nil {
		t.Fatalf("Update failed: %v", err)
	}

	if !repo.revokedOnUpd {
		t.Fatal("expected sessions to be revoked on password change")
	}
	hashed, ok := repo.updatedFields["password"].(string)
	if !ok || hashed == newPass {
		t.Fatalf("expected hashed password in update fields, got %v", repo.updatedFields["password"])
	}
	if err := bcrypt.CompareHashAndPassword([]byte(hashed), []byte(newPass)); err != nil {
		t.Fatalf("updated password is not valid bcrypt hash: %v", err)
	}
}

func TestCreateUserRejectsShortPassword(t *testing.T) {
	repo := &stubUserRepo{}
	svc := user.NewService(repo)

	if err := svc.CreateUser(&user.CreateUserRequest{
		Username: "bob",
		Password: "123",
	}); err == nil {
		t.Fatal("expected error when password is shorter than 8 characters")
	}
}
