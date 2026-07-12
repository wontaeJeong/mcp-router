package main

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httputil"
	"net/url"

	"github.com/go-chi/chi/v5"

	"mcp-router/apps/router/internal/security"
)

func newAdminUIProxy(ctx context.Context, policy *security.Policy, targetAddress string) (http.Handler, error) {
	target, err := url.ParseRequestURI(targetAddress)
	if err != nil {
		return nil, fmt.Errorf("parse admin web URL: %w", err)
	}
	if err := policy.ValidateURL(ctx, target); err != nil {
		return nil, fmt.Errorf("validate admin web URL: %w", err)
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
	}, nil
}

func sanitizeAdminUIHeaders(headers http.Header) {
	headers.Del("Authorization")
	headers.Del("Cookie")
}

func mountAdmin(router chi.Router, login http.Handler, callback http.Handler, ui http.Handler) {
	router.Get("/admin", func(writer http.ResponseWriter, request *http.Request) {
		http.Redirect(writer, request, "/admin/", http.StatusMovedPermanently)
	})
	router.Get("/admin/login", login.ServeHTTP)
	router.Get("/admin/oidc/callback", callback.ServeHTTP)
	router.Handle("/api/admin/*", login)
	router.Handle("/admin/*", ui)
}
