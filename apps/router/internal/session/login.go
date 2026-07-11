package session

import (
	"context"
	"errors"
	"fmt"
	"net/http"
)

func (manager *Manager) Login(ctx context.Context, identity Identity) (LoginResult, error) {
	now := manager.clock.Now()
	sessionID, value, err := manager.newSession(identity, now)
	if err != nil {
		return LoginResult{}, err
	}
	if err := manager.repository.Create(ctx, value); err != nil {
		return LoginResult{}, fmt.Errorf("create admin session: %w", err)
	}
	return manager.loginResult(sessionID, value), nil
}

func (manager *Manager) LoginReplacing(ctx context.Context, request *http.Request, identity Identity) (LoginResult, error) {
	previousID, err := manager.requestSessionID(request)
	if errors.Is(err, ErrUnauthenticated) {
		return manager.Login(ctx, identity)
	}
	if err != nil {
		return LoginResult{}, err
	}
	now := manager.clock.Now()
	nextID, next, err := manager.newSession(identity, now)
	if err != nil {
		return LoginResult{}, err
	}
	if err := manager.repository.Rotate(ctx, hashID(previousID), next); err != nil {
		if errors.Is(err, ErrNotFound) {
			if err := manager.repository.Create(ctx, next); err != nil {
				return LoginResult{}, fmt.Errorf("replace missing admin session: %w", err)
			}
		} else {
			return LoginResult{}, fmt.Errorf("replace admin session: %w", err)
		}
	}
	return manager.loginResult(nextID, next), nil
}
