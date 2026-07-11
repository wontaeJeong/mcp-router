package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	if err := run(logger); err != nil {
		logger.Error("router.stop", "error", err)
		os.Exit(1)
	}
}

func run(logger *slog.Logger) error {
	address := os.Getenv("MCP_ROUTER_LISTEN_ADDR")
	if address == "" {
		address = ":8080"
	}

	server := &http.Server{
		Addr:              address,
		Handler:           newHandler(),
		ReadHeaderTimeout: 5 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	serveErrors := make(chan error, 1)
	go func() {
		logger.Info("router.start", "address", address, "auth_mode", "oidc_id_token_bearer")
		serveErrors <- server.ListenAndServe()
	}()

	select {
	case err := <-serveErrors:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		return server.Shutdown(shutdownCtx)
	}
}

func newHandler() http.Handler {
	router := chi.NewRouter()
	router.Get("/healthz", statusHandler(http.StatusOK, "ok"))
	router.Get("/readyz", statusHandler(http.StatusOK, "ready"))
	router.Get("/admin/login", statusHandler(http.StatusNotImplemented, "admin integration pending"))
	router.Get("/admin/oidc/callback", statusHandler(http.StatusNotImplemented, "admin integration pending"))
	router.Post("/admin/logout", statusHandler(http.StatusNotImplemented, "admin integration pending"))
	router.HandleFunc("/mcp/{slug}", statusHandler(http.StatusNotImplemented, "router integration pending"))
	return router
}

func statusHandler(status int, body string) http.HandlerFunc {
	return func(response http.ResponseWriter, _ *http.Request) {
		response.Header().Set("Content-Type", "text/plain; charset=utf-8")
		response.WriteHeader(status)
		_, _ = response.Write([]byte(body + "\n"))
	}
}
