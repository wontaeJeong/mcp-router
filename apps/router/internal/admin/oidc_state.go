package admin

import (
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"sync"
	"time"
)

var (
	ErrInvalidOIDCState  = errors.New("admin: invalid or expired OIDC state")
	ErrOIDCStateCapacity = errors.New("admin: OIDC state capacity reached")
)

const defaultMaxPendingStates = 4096

type StateStoreConfig struct {
	TTL        time.Duration
	MaxPending int
	Random     io.Reader
}

type OIDCState struct {
	State    string
	Nonce    string
	Verifier string
	Expires  time.Time
}

type StateStore struct {
	mu         sync.Mutex
	ttl        time.Duration
	maxPending int
	random     io.Reader
	states     map[string]OIDCState
}

func NewStateStore(config StateStoreConfig) *StateStore {
	if config.TTL <= 0 {
		config.TTL = 10 * time.Minute
	}
	if config.Random == nil {
		config.Random = rand.Reader
	}
	if config.MaxPending <= 0 {
		config.MaxPending = defaultMaxPendingStates
	}
	return &StateStore{ttl: config.TTL, maxPending: config.MaxPending, random: config.Random, states: make(map[string]OIDCState)}
}

func (store *StateStore) Create(now time.Time) (OIDCState, error) {
	state, err := stateToken(store.random)
	if err != nil {
		return OIDCState{}, err
	}
	nonce, err := stateToken(store.random)
	if err != nil {
		return OIDCState{}, err
	}
	verifier, err := stateToken(store.random)
	if err != nil {
		return OIDCState{}, err
	}
	entry := OIDCState{State: state, Nonce: nonce, Verifier: verifier, Expires: now.Add(store.ttl)}
	store.mu.Lock()
	defer store.mu.Unlock()
	for key, saved := range store.states {
		if !saved.Expires.After(now) {
			delete(store.states, key)
		}
	}
	if len(store.states) >= store.maxPending {
		return OIDCState{}, ErrOIDCStateCapacity
	}
	store.states[state] = entry
	return entry, nil
}

func (store *StateStore) Consume(state string, now time.Time) (OIDCState, error) {
	store.mu.Lock()
	defer store.mu.Unlock()
	entry, ok := store.states[state]
	if ok {
		delete(store.states, state)
	}
	if !ok || !entry.Expires.After(now) {
		return OIDCState{}, ErrInvalidOIDCState
	}
	return entry, nil
}

func stateToken(reader io.Reader) (string, error) {
	bytes := make([]byte, 32)
	if _, err := io.ReadFull(reader, bytes); err != nil {
		return "", fmt.Errorf("read OIDC random data: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(bytes), nil
}
