package session

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"net/http/httptest"
	"testing"
	"time"
)

func TestManager_Login_persists_only_the_session_ID_hash(t *testing.T) {
	clock := &testClock{now: time.Date(2026, time.January, 2, 3, 4, 5, 0, time.UTC)}
	repository := newTestRepository()
	manager := newTestManager(t, repository, clock)

	result, err := manager.Login(context.Background(), Identity{Subject: "subject", LoginID: "admin", Groups: []string{"admins"}})

	if err != nil {
		t.Fatalf("login: %v", err)
	}
	if len(repository.created) != 1 {
		t.Fatalf("created sessions = %d, want 1", len(repository.created))
	}
	wantHash := sha256.Sum256([]byte(result.Cookie.Value))
	if !bytes.Equal(repository.created[0].IDHash, wantHash[:]) {
		t.Fatal("repository did not receive the session ID hash")
	}
	if bytes.Equal(repository.created[0].IDHash, []byte(result.Cookie.Value)) {
		t.Fatal("repository received the raw session ID")
	}
	if got, want := repository.created[0].ExpiresAt, clock.now.Add(10*time.Minute); !got.Equal(want) {
		t.Fatalf("idle expiry = %v, want %v", got, want)
	}
	if got, want := repository.created[0].AbsoluteExpiresAt, clock.now.Add(time.Hour); !got.Equal(want) {
		t.Fatalf("absolute expiry = %v, want %v", got, want)
	}
}

func TestManager_Rotate_invalidates_the_old_session(t *testing.T) {
	clock := &testClock{now: time.Date(2026, time.January, 2, 3, 4, 5, 0, time.UTC)}
	repository := newTestRepository()
	manager := newTestManager(t, repository, clock)
	first, err := manager.Login(context.Background(), Identity{Subject: "subject", LoginID: "admin"})
	if err != nil {
		t.Fatalf("create first session: %v", err)
	}
	request := httptest.NewRequest("POST", "https://admin.example.test/api/admin/rotate", nil)
	request.AddCookie(first.Cookie)

	rotated, err := manager.Rotate(context.Background(), request)

	if err != nil {
		t.Fatalf("rotate: %v", err)
	}
	if rotated.Cookie.Value == first.Cookie.Value {
		t.Fatal("rotation reused the old session ID")
	}
	if len(repository.rotated) != 1 {
		t.Fatalf("rotations = %d, want 1", len(repository.rotated))
	}
	if _, err := manager.Authenticate(context.Background(), request); !errors.Is(err, ErrUnauthenticated) {
		t.Fatalf("old session error = %v, want unauthenticated", err)
	}
}

func TestManager_LoginReplacing_rotates_existing_session_to_new_identity(t *testing.T) {
	clock := &testClock{now: time.Date(2026, time.January, 2, 3, 4, 5, 0, time.UTC)}
	repository := newTestRepository()
	manager := newTestManager(t, repository, clock)
	first, err := manager.Login(context.Background(), Identity{Subject: "old", LoginID: "old-admin"})
	if err != nil {
		t.Fatalf("create first session: %v", err)
	}
	request := httptest.NewRequest("GET", "https://admin.example.test/admin/oidc/callback", nil)
	request.AddCookie(first.Cookie)

	replaced, err := manager.LoginReplacing(context.Background(), request, Identity{Subject: "new", LoginID: "new-admin", Groups: []string{"admins"}})

	if err != nil {
		t.Fatalf("replace login: %v", err)
	}
	if replaced.Subject != "new" || replaced.Cookie.Value == first.Cookie.Value {
		t.Fatalf("replacement = %#v", replaced)
	}
	if _, err := manager.Authenticate(context.Background(), request); !errors.Is(err, ErrUnauthenticated) {
		t.Fatalf("old session error = %v, want unauthenticated", err)
	}
}

func TestManager_Authenticate_rejects_expired_sessions(t *testing.T) {
	clock := &testClock{now: time.Date(2026, time.January, 2, 3, 4, 5, 0, time.UTC)}
	repository := newTestRepository()
	manager := newTestManager(t, repository, clock)
	login, err := manager.Login(context.Background(), Identity{Subject: "subject", LoginID: "admin"})
	if err != nil {
		t.Fatalf("login: %v", err)
	}
	for _, stored := range repository.sessions {
		stored.ExpiresAt = clock.now
		repository.sessions[string(stored.IDHash)] = stored
	}
	request := httptest.NewRequest("GET", "https://admin.example.test/api/admin/me", nil)
	request.AddCookie(login.Cookie)

	_, err = manager.Authenticate(context.Background(), request)

	if !errors.Is(err, ErrUnauthenticated) {
		t.Fatalf("authenticate error = %v, want unauthenticated", err)
	}
}

func TestManager_Authenticate_rejects_sessions_after_absolute_expiry(t *testing.T) {
	clock := &testClock{now: time.Date(2026, time.January, 2, 3, 4, 5, 0, time.UTC)}
	repository := newTestRepository()
	manager := newTestManager(t, repository, clock)
	login, err := manager.Login(context.Background(), Identity{Subject: "subject", LoginID: "admin"})
	if err != nil {
		t.Fatalf("login: %v", err)
	}
	for _, stored := range repository.sessions {
		stored.AbsoluteExpiresAt = clock.now
		repository.sessions[string(stored.IDHash)] = stored
	}
	request := httptest.NewRequest("GET", "https://admin.example.test/api/admin/me", nil)
	request.AddCookie(login.Cookie)

	_, err = manager.Authenticate(context.Background(), request)

	if !errors.Is(err, ErrUnauthenticated) {
		t.Fatalf("authenticate error = %v, want unauthenticated", err)
	}
}

func TestManager_Authenticate_touches_only_after_the_minimum_interval(t *testing.T) {
	clock := &testClock{now: time.Date(2026, time.January, 2, 3, 4, 5, 0, time.UTC)}
	repository := newTestRepository()
	manager := newTestManager(t, repository, clock)
	login, err := manager.Login(context.Background(), Identity{Subject: "subject", LoginID: "admin"})
	if err != nil {
		t.Fatalf("login: %v", err)
	}
	for _, stored := range repository.sessions {
		stored.LastSeenAt = clock.now.Add(-time.Minute)
		repository.sessions[string(stored.IDHash)] = stored
	}
	request := httptest.NewRequest("GET", "https://admin.example.test/api/admin/me", nil)
	request.AddCookie(login.Cookie)

	_, err = manager.Authenticate(context.Background(), request)

	if err != nil {
		t.Fatalf("authenticate before touch interval: %v", err)
	}
	if len(repository.touched) != 0 {
		t.Fatalf("touches = %d, want 0", len(repository.touched))
	}

	clock.now = clock.now.Add(5 * time.Minute)
	_, err = manager.Authenticate(context.Background(), request)

	if err != nil {
		t.Fatalf("authenticate after touch interval: %v", err)
	}
	if len(repository.touched) != 1 {
		t.Fatalf("touches = %d, want 1", len(repository.touched))
	}
}

func TestManager_Logout_and_cleanup_delegate_to_the_repository(t *testing.T) {
	clock := &testClock{now: time.Date(2026, time.January, 2, 3, 4, 5, 0, time.UTC)}
	repository := newTestRepository()
	manager := newTestManager(t, repository, clock)
	login, err := manager.Login(context.Background(), Identity{Subject: "subject", LoginID: "admin"})
	if err != nil {
		t.Fatalf("login: %v", err)
	}
	request := httptest.NewRequest("POST", "https://admin.example.test/api/admin/logout", nil)
	request.AddCookie(login.Cookie)
	repository.deletedExpired = 3

	logoutCookie, err := manager.Logout(context.Background(), request)
	deleted, cleanupErr := manager.Cleanup(context.Background())

	if err != nil {
		t.Fatalf("logout: %v", err)
	}
	if logoutCookie.MaxAge >= 0 {
		t.Fatalf("logout cookie MaxAge = %d, want negative", logoutCookie.MaxAge)
	}
	if cleanupErr != nil {
		t.Fatalf("cleanup: %v", cleanupErr)
	}
	if deleted != 3 {
		t.Fatalf("deleted = %d, want 3", deleted)
	}
}
