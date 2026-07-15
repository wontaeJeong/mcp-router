package admin

import (
	"context"
	"net/http"

	"mcp-router/apps/router/internal/session"
)

type SessionAuthorizer struct {
	sessions      *session.Manager
	allowedGroups []string
}

func NewSessionAuthorizer(sessions *session.Manager, allowedGroups []string) (*SessionAuthorizer, error) {
	if sessions == nil || len(allowedGroups) == 0 {
		return nil, ErrMissingAdapter
	}
	return &SessionAuthorizer{sessions: sessions, allowedGroups: append([]string(nil), allowedGroups...)}, nil
}

func (authorizer *SessionAuthorizer) Authorize(ctx context.Context, request *http.Request) (session.Authentication, error) {
	authentication, err := authorizer.sessions.Authenticate(ctx, request)
	if err != nil {
		return session.Authentication{}, err
	}
	if !hasAllowedGroup(authentication.Groups, authorizer.allowedGroups) {
		return session.Authentication{}, ErrNotAdmin
	}
	return authentication, nil
}

func (authorizer *SessionAuthorizer) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		if _, err := authorizer.Authorize(request.Context(), request); err != nil {
			writeSessionProblem(writer, request, err)
			return
		}
		next.ServeHTTP(writer, request)
	})
}
