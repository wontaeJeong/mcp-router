package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/oauth2"

	"mcp-router/apps/router/internal/admin"
	"mcp-router/apps/router/internal/authn"
	"mcp-router/apps/router/internal/proxy"
	"mcp-router/apps/router/internal/rewrite"
	"mcp-router/apps/router/internal/routing"
	"mcp-router/apps/router/internal/security"
	"mcp-router/apps/router/internal/session"
	"mcp-router/apps/router/internal/store"
)

type application struct {
	handler http.Handler
	close   func()
}

func newApplication(ctx context.Context) (application, runtimeConfig, error) {
	config, err := loadRuntimeConfig(os.Getenv)
	if err != nil {
		return application{}, runtimeConfig{}, err
	}
	policy := security.NewPolicy(config.Policy)
	pool, err := store.OpenPool(ctx, config.DatabaseURL)
	if err != nil {
		return application{}, runtimeConfig{}, err
	}
	app, err := composeApplication(ctx, config, policy, pool)
	if err != nil {
		pool.Close()
		return application{}, runtimeConfig{}, err
	}
	return app, config, nil
}

func composeApplication(ctx context.Context, config runtimeConfig, policy *security.Policy, pool *pgxpool.Pool) (application, error) {
	cipher, err := store.NewSecretCipherFromBase64(config.SecretKey)
	if err != nil {
		return application{}, fmt.Errorf("load route secret cipher: %w", err)
	}
	routes, err := store.NewRouteStore(pool, cipher)
	if err != nil {
		return application{}, fmt.Errorf("create route store: %w", err)
	}
	rules := store.NewRewriteRuleStore(pool)
	rewriter := rewrite.NewEngine(rules, rewrite.Config{MaxBodyBytes: int(config.MaxBodyBytes)})
	forwarder, err := proxy.NewForwarder(proxy.Config{Policy: policy, Rewriter: rewriter, Credentials: newCredentialProvider(cipher), MaxBodyBytes: config.MaxBodyBytes})
	if err != nil {
		return application{}, fmt.Errorf("create upstream forwarder: %w", err)
	}
	validatorConfig, err := authn.LoadConfig()
	if err != nil {
		return application{}, fmt.Errorf("load MCP OIDC configuration: %w", err)
	}
	rewriteContext := newRewriteContext(validatorConfig)
	validator, err := authn.NewOIDCIDTokenValidator(validatorConfig, authn.WithHTTPPolicy(policy))
	if err != nil {
		return application{}, fmt.Errorf("create MCP token validator: %w", err)
	}
	adminHandler, err := newAdminHandler(ctx, config, policy, pool, routes, rules, rewriter, rewriteContext)
	if err != nil {
		return application{}, err
	}
	adminUI, err := newAdminUIProxy(ctx, policy, config.AdminWebURL)
	if err != nil {
		return application{}, err
	}
	router := chi.NewRouter()
	router.Get("/healthz", statusHandler(http.StatusOK, "ok"))
	router.Get("/readyz", readyHandler(pool))
	adminAPI := adminPolicyHTTPClient(adminHandler.Router(), policy.HTTPClient(10*time.Second))
	mountAdmin(router, adminAPI, adminAPI, adminUI)
	router.Handle("/mcp/{slug}", authn.Middleware(validator)(routing.NewHandler(routes, forwarder)))
	return application{handler: router, close: pool.Close}, nil
}

func newRewriteContext(config authn.Config) admin.RewriteContext {
	return admin.NewRewriteContext(config.RewriteAllowedClaims, config.RewriteDeniedClaims, config.RewriteAllowAllClaims)
}

func newAdminHandler(ctx context.Context, config runtimeConfig, policy *security.Policy, pool *pgxpool.Pool, routes *store.RouteStore, rules *store.RewriteRuleStore, rewriter rewrite.Engine, rewriteContext admin.RewriteContext) (*admin.HTTPHandler, error) {
	oidcConfig := admin.OIDCConfigFromEnv(os.Getenv)
	oidcContext := context.WithValue(ctx, oauth2.HTTPClient, policy.HTTPClient(10*time.Second))
	oidcClient, err := admin.NewGoOIDCClient(oidcContext, oidcConfig)
	if err != nil {
		return nil, fmt.Errorf("create admin OIDC client: %w", err)
	}
	cookie := session.CookieConfig{}
	if config.LocalCookies {
		cookie = session.CookieConfig{Mode: session.CookieModeLocalHTTP, Name: "mcp-router-admin-local"}
	}
	sessions, err := session.NewManager(store.NewSessionStore(pool), session.Config{IdleTimeout: 30 * time.Minute,
		AbsoluteTTL: 8 * time.Hour, TouchInterval: 5 * time.Minute, Cookie: cookie})
	if err != nil {
		return nil, fmt.Errorf("create admin session manager: %w", err)
	}
	connection, err := admin.NewPolicyConnectionTester(policy, newPolicyProbe(policy))
	if err != nil {
		return nil, fmt.Errorf("create connection tester: %w", err)
	}
	preview, err := admin.NewRewritePreviewer(routes, rules, rewriter)
	if err != nil {
		return nil, fmt.Errorf("create rewrite previewer: %w", err)
	}
	handler, err := admin.NewHTTPHandler(admin.HTTPDependencies{OIDC: oidcClient, OIDCConfig: oidcConfig,
		States: admin.NewStateStore(admin.StateStoreConfig{}), Sessions: sessions, Routes: routes, Rules: rules,
		Audit: store.NewAuditStore(pool), Connection: connection, Preview: preview, RewriteContext: rewriteContext})
	if err != nil {
		return nil, fmt.Errorf("create admin HTTP handler: %w", err)
	}
	return handler, nil
}

func adminPolicyHTTPClient(next http.Handler, client *http.Client) http.Handler {
	return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		ctx := context.WithValue(request.Context(), oauth2.HTTPClient, client)
		next.ServeHTTP(writer, request.WithContext(ctx))
	})
}

func readyHandler(pool *pgxpool.Pool) http.HandlerFunc {
	return func(writer http.ResponseWriter, request *http.Request) {
		if err := pool.Ping(request.Context()); err != nil {
			statusHandler(http.StatusServiceUnavailable, "unavailable")(writer, request)
			return
		}
		statusHandler(http.StatusOK, "ready")(writer, request)
	}
}
