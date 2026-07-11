package session

import (
	"net/http"
	"time"
)

type CookieMode uint8

const (
	CookieModeProduction CookieMode = iota
	CookieModeLocalHTTP
)

type CookieConfig struct {
	Mode CookieMode
	Name string
}

type cookiePolicy struct {
	name   string
	secure bool
}

func (manager *Manager) sessionCookie(sessionID string) *http.Cookie {
	return &http.Cookie{Name: manager.cookie.name, Value: sessionID, Path: "/", Secure: manager.cookie.secure, HttpOnly: true, SameSite: http.SameSiteLaxMode}
}

func (manager *Manager) expiredCookie() *http.Cookie {
	return &http.Cookie{Name: manager.cookie.name, Value: "", Path: "/", Secure: manager.cookie.secure, HttpOnly: true, SameSite: http.SameSiteLaxMode, Expires: time.Unix(1, 0).UTC(), MaxAge: -1}
}

func newCookiePolicy(config CookieConfig) (cookiePolicy, error) {
	switch config.Mode {
	case CookieModeProduction:
		if config.Name != "" && config.Name != ProductionCookieName {
			return cookiePolicy{}, ErrInvalidConfig
		}
		return cookiePolicy{name: ProductionCookieName, secure: true}, nil
	case CookieModeLocalHTTP:
		if config.Name == "" || config.Name == ProductionCookieName {
			return cookiePolicy{}, ErrInvalidConfig
		}
		return cookiePolicy{name: config.Name}, nil
	default:
		return cookiePolicy{}, ErrInvalidConfig
	}
}
