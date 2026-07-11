package session

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"
)

const ProductionCookieName = "__Host-mcp-router-admin"

type Clock interface {
	Now() time.Time
}

type Config struct {
	IdleTimeout   time.Duration
	AbsoluteTTL   time.Duration
	TouchInterval time.Duration
	Cookie        CookieConfig
	Clock         Clock
	Random        io.Reader
}

type Identity struct {
	Subject string
	LoginID string
	Groups  []string
}

type Authentication struct {
	Identity
	CSRFToken string
}

type LoginResult struct {
	Cookie *http.Cookie
	Authentication
}

type Manager struct {
	repository    Repository
	idleTimeout   time.Duration
	absoluteTTL   time.Duration
	touchInterval time.Duration
	cookie        cookiePolicy
	clock         Clock
	random        io.Reader
}

func NewManager(repository Repository, config Config) (*Manager, error) {
	if config.IdleTimeout <= 0 || config.AbsoluteTTL <= 0 || config.TouchInterval <= 0 || config.TouchInterval > config.IdleTimeout {
		return nil, ErrInvalidConfig
	}
	cookie, err := newCookiePolicy(config.Cookie)
	if err != nil {
		return nil, err
	}
	if config.Clock == nil {
		config.Clock = systemClock{}
	}
	if config.Random == nil {
		config.Random = rand.Reader
	}
	return &Manager{
		repository: repository, idleTimeout: config.IdleTimeout, absoluteTTL: config.AbsoluteTTL,
		touchInterval: config.TouchInterval, cookie: cookie, clock: config.Clock, random: config.Random,
	}, nil
}

func (manager *Manager) Rotate(ctx context.Context, request *http.Request) (LoginResult, error) {
	current, sessionID, err := manager.activeSession(ctx, request)
	if err != nil {
		return LoginResult{}, err
	}
	now := manager.clock.Now()
	nextID, next, err := manager.newSession(Identity{Subject: current.Subject, LoginID: current.LoginID, Groups: current.Groups}, now)
	if err != nil {
		return LoginResult{}, err
	}
	if err := manager.repository.Rotate(ctx, hashID(sessionID), next); err != nil {
		return LoginResult{}, mapRepositoryError("rotate admin session", err)
	}
	return manager.loginResult(nextID, next), nil
}

func (manager *Manager) Authenticate(ctx context.Context, request *http.Request) (Authentication, error) {
	value, _, err := manager.activeSession(ctx, request)
	if err != nil {
		return Authentication{}, err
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

func (manager *Manager) Logout(ctx context.Context, request *http.Request) (*http.Cookie, error) {
	sessionID, err := manager.requestSessionID(request)
	if err != nil {
		return nil, err
	}
	if err := manager.repository.DeleteByIDHash(ctx, hashID(sessionID)); err != nil {
		return nil, fmt.Errorf("delete admin session: %w", err)
	}
	return manager.expiredCookie(), nil
}

func (manager *Manager) Cleanup(ctx context.Context) (int64, error) {
	deleted, err := manager.repository.DeleteExpired(ctx, manager.clock.Now())
	if err != nil {
		return 0, fmt.Errorf("delete expired admin sessions: %w", err)
	}
	return deleted, nil
}

func (manager *Manager) activeSession(ctx context.Context, request *http.Request) (Session, string, error) {
	sessionID, err := manager.requestSessionID(request)
	if err != nil {
		return Session{}, "", err
	}
	value, err := manager.repository.FindActiveByIDHash(ctx, hashID(sessionID), manager.clock.Now())
	if err != nil {
		return Session{}, "", mapRepositoryError("find active admin session", err)
	}
	return value, sessionID, nil
}

func (manager *Manager) requestSessionID(request *http.Request) (string, error) {
	cookie, err := request.Cookie(manager.cookie.name)
	if err != nil || cookie.Value == "" {
		return "", ErrUnauthenticated
	}
	return cookie.Value, nil
}

func (manager *Manager) newSession(identity Identity, now time.Time) (string, Session, error) {
	sessionID, err := randomToken(manager.random)
	if err != nil {
		return "", Session{}, err
	}
	csrfSecret, err := randomBytes(manager.random)
	if err != nil {
		return "", Session{}, err
	}
	absoluteExpiry := now.Add(manager.absoluteTTL)
	return sessionID, Session{IDHash: hashID(sessionID), Subject: identity.Subject, LoginID: identity.LoginID,
		Groups: append([]string(nil), identity.Groups...), CSRFSecret: csrfSecret, ExpiresAt: expiry(now, manager.idleTimeout, absoluteExpiry),
		AbsoluteExpiresAt: absoluteExpiry, CreatedAt: now, LastSeenAt: now}, nil
}

func (manager *Manager) loginResult(sessionID string, value Session) LoginResult {
	return LoginResult{Cookie: manager.sessionCookie(sessionID), Authentication: authentication(value)}
}

func authentication(value Session) Authentication {
	return Authentication{Identity: Identity{Subject: value.Subject, LoginID: value.LoginID, Groups: append([]string(nil), value.Groups...)}, CSRFToken: base64.RawURLEncoding.EncodeToString(value.CSRFSecret)}
}

func hashID(sessionID string) []byte {
	hash := sha256.Sum256([]byte(sessionID))
	return hash[:]
}

func randomToken(reader io.Reader) (string, error) {
	value, err := randomBytes(reader)
	if err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(value), nil
}

func randomBytes(reader io.Reader) ([]byte, error) {
	value := make([]byte, 32)
	if _, err := io.ReadFull(reader, value); err != nil {
		return nil, fmt.Errorf("read random session data: %w", err)
	}
	return value, nil
}

func expiry(now time.Time, idle time.Duration, absolute time.Time) time.Time {
	idleExpiry := now.Add(idle)
	if idleExpiry.Before(absolute) {
		return idleExpiry
	}
	return absolute
}

func mapRepositoryError(operation string, err error) error {
	if errors.Is(err, ErrNotFound) {
		return ErrUnauthenticated
	}
	return fmt.Errorf("%s: %w", operation, err)
}

type systemClock struct{}

func (systemClock) Now() time.Time {
	return time.Now()
}
