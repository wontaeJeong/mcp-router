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
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	app, config, err := newApplication(ctx)
	if err != nil {
		return err
	}
	defer app.close()

	server := &http.Server{
		Addr:              config.Address,
		Handler:           app.handler,
		ReadHeaderTimeout: 5 * time.Second,
	}

	serveErrors := make(chan error, 1)
	go func() {
		logger.Info("router.start", "address", config.Address, "auth_mode", "oidc_id_token_bearer")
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
	return router
}

func statusHandler(status int, body string) http.HandlerFunc {
	return func(response http.ResponseWriter, _ *http.Request) {
		response.Header().Set("Content-Type", "text/plain; charset=utf-8")
		response.WriteHeader(status)
		_, _ = response.Write([]byte(body + "\n"))
	}
}
