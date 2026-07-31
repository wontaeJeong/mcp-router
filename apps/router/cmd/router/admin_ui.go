package main

import (
	"context"
	"errors"
	"net/http"
	"net/http/httputil"
	"strings"

	"github.com/go-chi/chi/v5"

	"mcp-router/apps/router/internal/admin"
	"mcp-router/apps/router/internal/session"
)

const immutableAssetCacheControl = "public, max-age=31536000, immutable"

type adminShellAuthorizer interface {
	Authorize(context.Context, *http.Request) (session.Authentication, error)
}

type adminHandlers struct {
	login    http.Handler
	callback http.Handler
	api      http.Handler
	assets   http.Handler
	shell    http.Handler
}

func newAdminUIProxy(ctx context.Context, targetAddress string) (http.Handler, error) {
	target, policy, err := newAdminUITarget(ctx, targetAddress)
	if err != nil {
		return nil, err
	}
	return &httputil.ReverseProxy{
		Transport: policy.Transport(),
		Rewrite: func(request *httputil.ProxyRequest) {
			request.SetURL(target)
			request.Out.URL.Path = request.In.URL.Path
			request.Out.URL.RawPath = request.In.URL.RawPath
			request.Out.URL.RawQuery = request.In.URL.RawQuery
			request.Out.Host = target.Host
			sanitizeAdminUIHeaders(request.Out.Header)
		},
		ErrorHandler: func(writer http.ResponseWriter, _ *http.Request, _ error) {
			http.Error(writer, "admin UI unavailable", http.StatusBadGateway)
		},
		ModifyResponse: func(response *http.Response) error {
			if strings.HasPrefix(response.Request.URL.Path, "/admin/assets/") {
				response.Header.Set("Cache-Control", immutableAssetCacheControl)
			}
			return nil
		},
	}, nil
}

func newAdminShellHandler(authorizer adminShellAuthorizer, ui http.Handler) http.Handler {
	return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		if _, err := authorizer.Authorize(request.Context(), request); err != nil {
			writer.Header().Set("Cache-Control", "no-store")
			if errors.Is(err, session.ErrUnauthenticated) {
				http.Redirect(writer, request, "/admin/login", http.StatusFound)
				return
			}
			if errors.Is(err, admin.ErrNotAdmin) {
				http.Error(writer, http.StatusText(http.StatusForbidden), http.StatusForbidden)
				return
			}
			http.Error(writer, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
			return
		}
		if request.URL.Path == "/admin" {
			http.Redirect(writer, request, "/admin/", http.StatusMovedPermanently)
			return
		}
		ui.ServeHTTP(writer, request)
	})
}

func mountAdmin(router chi.Router, handlers adminHandlers) {
	router.Get("/admin", handlers.shell.ServeHTTP)
	router.Get("/admin/login", handlers.login.ServeHTTP)
	router.Get("/admin/oidc/callback", handlers.callback.ServeHTTP)
	router.Get("/admin/assets/*", handlers.assets.ServeHTTP)
	router.Handle("/api/v1/*", handlers.api)
	router.Get("/admin/*", handlers.shell.ServeHTTP)
}
