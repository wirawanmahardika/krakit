package auth_test

import (
	"testing"
	"time"

	"krakit-backend/internal/modules/auth"
	"krakit-backend/internal/platform/token"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type memoryAuthRepo struct {
	users  map[string]*auth.Credentials
	tokens map[string]*auth.RefreshToken // keyed by token_hash
	nextID uint
}

func newMemoryAuthRepo(t *testing.T) *memoryAuthRepo {
	t.Helper()
	hashed, err := bcrypt.GenerateFromPassword([]byte("joko-password"), bcrypt.MinCost)
	if err != nil {
		t.Fatalf("failed to hash test password: %v", err)
	}
	return &memoryAuthRepo{
		users: map[string]*auth.Credentials{
			"joko": {ID: 7, Username: "joko", Password: string(hashed)},
		},
		tokens: make(map[string]*auth.RefreshToken),
		nextID: 1,
	}
}

func (r *memoryAuthRepo) FindByUsername(username string) (*auth.Credentials, error) {
	u, ok := r.users[username]
	if !ok {
		return nil, gorm.ErrRecordNotFound
	}
	return u, nil
}

func (r *memoryAuthRepo) UserExists(userID uint) (bool, error) {
	for _, u := range r.users {
		if u.ID == userID {
			return true, nil
		}
	}
	return false, nil
}

func (r *memoryAuthRepo) CreateRefreshToken(rt *auth.RefreshToken) error {
	cp := *rt
	cp.ID = r.nextID
	r.nextID++
	r.tokens[cp.TokenHash] = &cp
	return nil
}

func (r *memoryAuthRepo) FindRefreshTokenByHash(tokenHash string) (*auth.RefreshToken, error) {
	rt, ok := r.tokens[tokenHash]
	if !ok {
		return nil, auth.ErrRefreshTokenNotFound
	}
	cp := *rt
	return &cp, nil
}

func (r *memoryAuthRepo) RotateRefreshToken(oldID uint, replacedByJTI string, next *auth.RefreshToken) error {
	now := time.Now().UTC()
	var old *auth.RefreshToken
	for _, rt := range r.tokens {
		if rt.ID == oldID {
			old = rt
			break
		}
	}
	if old == nil || old.RevokedAt != nil {
		return auth.ErrRefreshTokenReuse
	}
	old.RevokedAt = &now
	old.ReplacedByJTI = &replacedByJTI
	return r.CreateRefreshToken(next)
}

func (r *memoryAuthRepo) RevokeRefreshTokenByHash(tokenHash string) error {
	if rt, ok := r.tokens[tokenHash]; ok && rt.RevokedAt == nil {
		now := time.Now().UTC()
		rt.RevokedAt = &now
	}
	return nil
}

func (r *memoryAuthRepo) RevokeTokenFamily(familyID string) error {
	now := time.Now().UTC()
	for _, rt := range r.tokens {
		if rt.FamilyID == familyID && rt.RevokedAt == nil {
			rt.RevokedAt = &now
		}
	}
	return nil
}

func newTestTokenManager(t *testing.T) *token.Manager {
	t.Helper()
	m, err := token.NewManager(token.Config{
		Secret:     "0123456789abcdef0123456789abcdef",
		Issuer:     "krakit-api",
		Audience:   "krakit-client",
		AccessTTL:  15 * time.Minute,
		RefreshTTL: 7 * 24 * time.Hour,
	})
	if err != nil {
		t.Fatalf("NewManager failed: %v", err)
	}
	return m
}

func TestRefreshRotationAndReuseDetection(t *testing.T) {
	repo := newMemoryAuthRepo(t)
	tm := newTestTokenManager(t)
	svc := auth.NewService(repo, tm, auth.Config{
		AdminUser:     "admin",
		AdminPassword: "admin-password",
	})

	// 1. Login as DB user
	pair1, err := svc.Login(&auth.LoginRequest{Username: "joko", Password: "joko-password"})
	if err != nil {
		t.Fatalf("login failed: %v", err)
	}
	if pair1.Role != "client" || pair1.AccessToken == "" || pair1.RefreshToken == "" {
		t.Fatalf("unexpected token pair: %+v", pair1)
	}
	// Raw refresh token must never be stored directly
	if _, rawStored := repo.tokens[pair1.RefreshToken]; rawStored {
		t.Fatal("raw refresh token should not be stored; expected SHA-256 hash")
	}

	// 2. Refresh rotates to a new token pair in the same family
	pair2, err := svc.Refresh(pair1.RefreshToken)
	if err != nil {
		t.Fatalf("refresh failed: %v", err)
	}
	if pair2.RefreshToken == pair1.RefreshToken {
		t.Fatal("expected refresh token to rotate to a new value")
	}

	// 3. Reuse attack: replaying pair1.RefreshToken must fail AND revoke the entire family (including pair2!)
	if _, err := svc.Refresh(pair1.RefreshToken); err == nil {
		t.Fatal("expected replayed refresh token to fail")
	}
	if _, err := svc.Refresh(pair2.RefreshToken); err == nil {
		t.Fatal("expected active sibling token in compromised family to be revoked after reuse detection")
	}
}

func TestLoginUnifiedErrorAndNoUsernameEnumeration(t *testing.T) {
	repo := newMemoryAuthRepo(t)
	tm := newTestTokenManager(t)
	svc := auth.NewService(repo, tm, auth.Config{
		AdminUser:     "admin",
		AdminPassword: "admin-password",
	})

	_, errUnknown := svc.Login(&auth.LoginRequest{Username: "nonexistent", Password: "wrong"})
	_, errWrongPass := svc.Login(&auth.LoginRequest{Username: "joko", Password: "wrong"})

	if errUnknown == nil || errWrongPass == nil {
		t.Fatal("expected errors for invalid credentials")
	}
	if errUnknown.Error() != errWrongPass.Error() {
		t.Fatalf("login errors should match to prevent username enumeration: %q vs %q", errUnknown.Error(), errWrongPass.Error())
	}
}

func TestRefreshRejectedWhenUserDeleted(t *testing.T) {
	repo := newMemoryAuthRepo(t)
	tm := newTestTokenManager(t)
	svc := auth.NewService(repo, tm, auth.Config{})

	pair, err := svc.Login(&auth.LoginRequest{Username: "joko", Password: "joko-password"})
	if err != nil {
		t.Fatalf("login failed: %v", err)
	}

	delete(repo.users, "joko")

	if _, err := svc.Refresh(pair.RefreshToken); err == nil {
		t.Fatal("expected refresh to fail after user deletion")
	}
}

func TestLogoutRevokesRefreshToken(t *testing.T) {
	repo := newMemoryAuthRepo(t)
	tm := newTestTokenManager(t)
	svc := auth.NewService(repo, tm, auth.Config{
		AdminUser:     "admin",
		AdminPassword: "admin-password",
	})

	pair, err := svc.Login(&auth.LoginRequest{Username: "admin", Password: "admin-password"})
	if err != nil {
		t.Fatalf("admin login failed: %v", err)
	}
	if err := svc.Logout(pair.RefreshToken); err != nil {
		t.Fatalf("logout failed: %v", err)
	}
	if _, err := svc.Refresh(pair.RefreshToken); err == nil {
		t.Fatal("expected refresh after logout to fail")
	}
}
