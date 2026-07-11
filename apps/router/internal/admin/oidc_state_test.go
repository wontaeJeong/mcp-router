package admin

import (
	"crypto/rand"
	"errors"
	"testing"
	"time"
)

func TestStateStore_Consume_rejects_mismatched_and_replayed_state(t *testing.T) {
	// Given
	store := NewStateStore(StateStoreConfig{TTL: time.Minute, Random: rand.Reader})
	state, err := store.Create(time.Now())
	if err != nil {
		t.Fatalf("create state: %v", err)
	}

	// When
	_, mismatch := store.Consume("different", time.Now())
	entry, first := store.Consume(state.State, time.Now())
	_, replay := store.Consume(state.State, time.Now())

	// Then
	if mismatch == nil {
		t.Fatal("mismatched state was accepted")
	}
	if first != nil || entry.Nonce == "" || entry.Verifier == "" {
		t.Fatalf("first consume = %#v, %v", entry, first)
	}
	if replay == nil {
		t.Fatal("replayed state was accepted")
	}
}

func TestStateStore_Create_rejects_when_pending_capacity_is_reached(t *testing.T) {
	// Given
	store := NewStateStore(StateStoreConfig{TTL: time.Minute, MaxPending: 1, Random: rand.Reader})
	if _, err := store.Create(time.Now()); err != nil {
		t.Fatalf("create first state: %v", err)
	}

	// When
	_, err := store.Create(time.Now())

	// Then
	if !errors.Is(err, ErrOIDCStateCapacity) {
		t.Fatalf("second state error = %v, want capacity", err)
	}
}
