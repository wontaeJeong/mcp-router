package session

import (
	"context"
	"crypto/subtle"
	"encoding/base64"
	"fmt"
	"net/http"
	"net/url"
)

const CSRFHeaderName = "X-CSRF-Token"

type ErrorCode string

const (
	ErrorCodeInvalidConfig   ErrorCode = "invalid session configuration"
	ErrorCodeUnauthenticated ErrorCode = "unauthenticated"
	ErrorCodeCSRF            ErrorCode = "csrf validation failed"
	ErrorCodeOrigin          ErrorCode = "origin validation failed"
)

type Error struct {
	Code ErrorCode
}

func (errorValue Error) Error() string {
	return "session: " + string(errorValue.Code)
}

var (
	ErrInvalidConfig   = Error{Code: ErrorCodeInvalidConfig}
	ErrUnauthenticated = Error{Code: ErrorCodeUnauthenticated}
	ErrCSRF            = Error{Code: ErrorCodeCSRF}
	ErrOrigin          = Error{Code: ErrorCodeOrigin}
)

func (manager *Manager) AuthorizeStateChange(ctx context.Context, request *http.Request) (Authentication, error) {
	value, _, err := manager.activeSession(ctx, request)
	if err != nil {
		return Authentication{}, err
	}
	if err := manager.validateOrigin(request); err != nil {
		return Authentication{}, err
	}
	if !validCSRFToken(request.Header.Values(CSRFHeaderName), value.CSRFSecret) {
		return Authentication{}, ErrCSRF
	}
	now := manager.clock.Now()
	if !value.LastSeenAt.Add(manager.touchInterval).After(now) {
		touch := Touch{IDHash: value.IDHash, ExpiresAt: expiry(now, manager.idleTimeout, value.AbsoluteExpiresAt), SeenAt: now, MinimumInterval: manager.touchInterval}
		if err := manager.repository.Touch(ctx, touch); err != nil {
			return Authentication{}, fmt.Errorf("touch admin session: %w", err)
		}
	}
	return authentication(value), nil
}

func (manager *Manager) validateOrigin(request *http.Request) error {
	expected := url.URL{Scheme: "http", Host: request.Host}
	if manager.cookie.secure {
		expected.Scheme = "https"
	}
	if request.Host == "" {
		return ErrOrigin
	}
	if origins := request.Header.Values("Origin"); len(origins) > 0 {
		if len(origins) != 1 || !matchesOrigin(origins[0], expected, false) {
			return ErrOrigin
		}
		return nil
	}
	referers := request.Header.Values("Referer")
	if len(referers) != 1 || !matchesOrigin(referers[0], expected, true) {
		return ErrOrigin
	}
	return nil
}

func validCSRFToken(values []string, secret []byte) bool {
	if len(values) != 1 {
		return false
	}
	token, err := base64.RawURLEncoding.DecodeString(values[0])
	if err != nil {
		return false
	}
	return subtle.ConstantTimeCompare(token, secret) == 1
}

func matchesOrigin(value string, expected url.URL, referer bool) bool {
	parsed, err := url.Parse(value)
	if err != nil || parsed.User != nil || parsed.Scheme != expected.Scheme || parsed.Host != expected.Host {
		return false
	}
	if referer {
		return true
	}
	return parsed.Path == "" && parsed.RawQuery == "" && parsed.Fragment == ""
}
