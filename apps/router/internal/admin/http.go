package admin

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/netip"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"

	"mcp-router/apps/router/internal/audit"
	"mcp-router/apps/router/internal/session"
)

type HTTPDependencies struct {
	OIDC              OIDCClient
	OIDCConfig        OIDCConfig
	States            *StateStore
	Sessions          *session.Manager
	Routes            RouteRepository
	Rules             RewriteRuleRepository
	Audit             audit.Repository
	Connection        ConnectionTester
	Preview           Previewer
	RewriteContext    RewriteContext
	TrustedProxyCIDRs []netip.Prefix
}

type HTTPHandler struct {
	dependencies HTTPDependencies
	authorizer   *SessionAuthorizer
}

func NewHTTPHandler(dependencies HTTPDependencies) (*HTTPHandler, error) {
	if dependencies.OIDC == nil || !dependencies.OIDCConfig.Valid() || dependencies.States == nil || dependencies.Sessions == nil ||
		dependencies.Routes == nil || dependencies.Rules == nil || dependencies.Audit == nil || dependencies.Connection == nil || dependencies.Preview == nil {
		return nil, ErrMissingAdapter
	}
	if dependencies.RewriteContext == nil {
		dependencies.RewriteContext = NewRewriteContext(nil, nil, false)
	}
	authorizer, err := NewSessionAuthorizer(dependencies.Sessions, dependencies.OIDCConfig.AllowedGroups)
	if err != nil {
		return nil, err
	}
	return &HTTPHandler{dependencies: dependencies, authorizer: authorizer}, nil
}

func (handler *HTTPHandler) Router() http.Handler {
	router := chi.NewRouter()
	router.Get("/admin/login", handler.login)
	router.Get("/admin/oidc/callback", handler.callback)
	router.Route("/api/v1", func(api chi.Router) {
		api.Use(handler.authorizer.Middleware)
		api.Get("/me", handler.me)
		api.Get("/rewrite-context-schema", handler.rewriteContextSchema)
		api.Post("/logout", handler.logout)
		api.Get("/mcps", handler.listRoutes)
		api.Post("/mcps", handler.createRoute)
		api.Get("/mcps/{id}", handler.getRoute)
		api.Put("/mcps/{id}", handler.updateRoute)
		api.Delete("/mcps/{id}", handler.disableRoute)
		api.Post("/mcps/{id}/connection-test", handler.connectionTest)
		api.Get("/mcps/{id}/rewrite-rules", handler.listRules)
		api.Post("/mcps/{id}/rewrite-rules", handler.createRule)
		api.Put("/mcps/{id}/rewrite-rules/{ruleID}", handler.updateRule)
		api.Delete("/mcps/{id}/rewrite-rules/{ruleID}", handler.deleteRule)
		api.Post("/mcps/{id}/rewrite-preview", handler.preview)
		api.Get("/audit-events", handler.listAudit)
	})
	return router
}

func (handler *HTTPHandler) login(writer http.ResponseWriter, request *http.Request) {
	state, err := handler.dependencies.States.Create(time.Now())
	if err != nil {
		if errors.Is(err, ErrOIDCStateCapacity) {
			writer.Header().Set("Retry-After", "60")
			writeProblem(writer, request, http.StatusServiceUnavailable, "login_temporarily_unavailable")
			return
		}
		writeProblem(writer, request, http.StatusInternalServerError, "internal_error")
		return
	}
	http.Redirect(writer, request, handler.dependencies.OIDC.AuthorizationURL(state), http.StatusFound)
}

func (handler *HTTPHandler) callback(writer http.ResponseWriter, request *http.Request) {
	if !callbackMatches(request, handler.dependencies.OIDCConfig.RedirectURL, handler.dependencies.TrustedProxyCIDRs) {
		writeProblem(writer, request, http.StatusBadRequest, "invalid_callback")
		return
	}
	state, err := handler.dependencies.States.Consume(request.URL.Query().Get("state"), time.Now())
	if err != nil {
		writeProblem(writer, request, http.StatusBadRequest, "invalid_state")
		return
	}
	if request.URL.Query().Get("error") != "" || request.URL.Query().Get("code") == "" {
		writeProblem(writer, request, http.StatusBadRequest, "oidc_callback_failed")
		return
	}
	claims, err := handler.dependencies.OIDC.Exchange(request.Context(), request.URL.Query().Get("code"), state.Verifier)
	if err != nil {
		writeProblem(writer, request, http.StatusUnauthorized, "oidc_verification_failed")
		return
	}
	identity, err := adminIdentity(handler.dependencies.OIDCConfig, claims, state)
	if errors.Is(err, ErrNotAdmin) {
		writeProblem(writer, request, http.StatusForbidden, "admin_group_required")
		return
	}
	if err != nil {
		writeProblem(writer, request, http.StatusUnauthorized, "oidc_verification_failed")
		return
	}
	login, err := handler.dependencies.Sessions.LoginReplacing(request.Context(), request, session.Identity{Subject: identity.Subject, LoginID: identity.LoginID, Groups: identity.Groups})
	if err != nil {
		writeProblem(writer, request, http.StatusInternalServerError, "internal_error")
		return
	}
	if err := handler.appendAudit(request.Context(), identity, "admin.login", "admin_session", "", requestID(request), nil, nil); err != nil {
		writeProblem(writer, request, http.StatusInternalServerError, "internal_error")
		return
	}
	http.SetCookie(writer, login.Cookie)
	http.Redirect(writer, request, "/admin/", http.StatusFound)
}

func (handler *HTTPHandler) me(writer http.ResponseWriter, request *http.Request) {
	authentication, err := handler.dependencies.Sessions.Authenticate(request.Context(), request)
	if err != nil {
		writeSessionProblem(writer, request, err)
		return
	}
	writeJSON(writer, http.StatusOK, adminIdentityResponse{Subject: authentication.Subject, LoginID: authentication.LoginID, Groups: authentication.Groups, CSRFToken: authentication.CSRFToken})
}

func (handler *HTTPHandler) readStateChange(writer http.ResponseWriter, request *http.Request) (session.Authentication, bool) {
	authentication, err := handler.dependencies.Sessions.AuthorizeStateChange(request.Context(), request)
	if err != nil {
		writeSessionProblem(writer, request, err)
		return session.Authentication{}, false
	}
	return authentication, true
}

func writeSessionProblem(writer http.ResponseWriter, request *http.Request, err error) {
	if errors.Is(err, session.ErrUnauthenticated) {
		writeProblem(writer, request, http.StatusUnauthorized, "unauthenticated")
		return
	}
	if errors.Is(err, session.ErrCSRF) || errors.Is(err, session.ErrOrigin) {
		writeProblem(writer, request, http.StatusForbidden, "csrf_failed")
		return
	}
	if errors.Is(err, ErrNotAdmin) {
		writeProblem(writer, request, http.StatusForbidden, "admin_group_required")
		return
	}
	writeProblem(writer, request, http.StatusInternalServerError, "internal_error")
}

type adminIdentityResponse struct {
	Subject   string   `json:"subject"`
	LoginID   string   `json:"loginId"`
	Groups    []string `json:"groups"`
	CSRFToken string   `json:"csrfToken"`
}

func writeJSON(writer http.ResponseWriter, status int, value any) {
	if writer.Header().Get("Content-Type") == "" {
		writer.Header().Set("Content-Type", "application/json")
	}
	writer.WriteHeader(status)
	_ = json.NewEncoder(writer).Encode(value)
}

func writeProblem(writer http.ResponseWriter, request *http.Request, status int, title string) {
	writer.Header().Set("Content-Type", "application/problem+json")
	writeJSON(writer, status, problem{Type: "about:blank", Title: strings.ReplaceAll(title, "_", " "), Status: status, RequestID: requestID(request)})
}

type problem struct {
	Type      string `json:"type"`
	Title     string `json:"title"`
	Status    int    `json:"status"`
	RequestID string `json:"requestId"`
}

func requestID(request *http.Request) string { return request.Header.Get("X-Request-ID") }

func (handler *HTTPHandler) appendAudit(ctx context.Context, identity AdminIdentity, action string, resourceType string, resourceID string, id string, before json.RawMessage, after json.RawMessage) error {
	_, err := handler.dependencies.Audit.Append(ctx, audit.Event{ActorSubject: identity.Subject, ActorLoginID: identity.LoginID, Action: action, ResourceType: resourceType, ResourceID: resourceID, RequestID: id, BeforeData: before, AfterData: after})
	return err
}

func toAdminIdentity(authentication session.Authentication) AdminIdentity {
	return AdminIdentity{Subject: authentication.Subject, LoginID: authentication.LoginID, Groups: authentication.Groups}
}
