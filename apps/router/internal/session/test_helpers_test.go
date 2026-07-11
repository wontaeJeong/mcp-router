package session

import (
	"context"
	"io"
	"testing"
	"time"
)

type testClock struct {
	now time.Time
}

func (clock *testClock) Now() time.Time {
	return clock.now
}

type testRandom struct {
	next byte
}

func (random *testRandom) Read(bytes []byte) (int, error) {
	for index := range bytes {
		bytes[index] = random.next
		random.next++
	}
	return len(bytes), nil
}

var _ io.Reader = (*testRandom)(nil)

type testRotation struct {
	previous []byte
	next     Session
}

type testRepository struct {
	sessions       map[string]Session
	created        []Session
	rotated        []testRotation
	touched        []Touch
	deletedExpired int64
}

func newTestRepository() *testRepository {
	return &testRepository{sessions: make(map[string]Session)}
}

func (repository *testRepository) Create(_ context.Context, value Session) error {
	repository.created = append(repository.created, value)
	repository.sessions[string(value.IDHash)] = value
	return nil
}

func (repository *testRepository) Rotate(_ context.Context, previous []byte, next Session) error {
	if _, exists := repository.sessions[string(previous)]; !exists {
		return ErrNotFound
	}
	delete(repository.sessions, string(previous))
	repository.rotated = append(repository.rotated, testRotation{previous: previous, next: next})
	repository.sessions[string(next.IDHash)] = next
	return nil
}

func (repository *testRepository) FindByIDHash(_ context.Context, hash []byte) (Session, error) {
	value, exists := repository.sessions[string(hash)]
	if !exists {
		return Session{}, ErrNotFound
	}
	return value, nil
}

func (repository *testRepository) FindActiveByIDHash(ctx context.Context, hash []byte, now time.Time) (Session, error) {
	value, err := repository.FindByIDHash(ctx, hash)
	if err != nil || !value.ExpiresAt.After(now) || !value.AbsoluteExpiresAt.After(now) {
		return Session{}, ErrNotFound
	}
	return value, nil
}

func (repository *testRepository) Touch(_ context.Context, value Touch) error {
	repository.touched = append(repository.touched, value)
	return nil
}

func (repository *testRepository) DeleteByIDHash(_ context.Context, hash []byte) error {
	delete(repository.sessions, string(hash))
	return nil
}

func (repository *testRepository) DeleteExpired(_ context.Context, _ time.Time) (int64, error) {
	return repository.deletedExpired, nil
}

func newTestManager(t *testing.T, repository Repository, clock Clock) *Manager {
	t.Helper()
	manager, err := NewManager(repository, Config{
		IdleTimeout:   10 * time.Minute,
		AbsoluteTTL:   time.Hour,
		TouchInterval: 5 * time.Minute,
		Clock:         clock,
		Random:        &testRandom{},
	})
	if err != nil {
		t.Fatalf("new manager: %v", err)
	}
	return manager
}
