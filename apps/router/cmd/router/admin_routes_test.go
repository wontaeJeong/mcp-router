package main

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
)

func TestMountAdmin_routesUISeparately(t *testing.T) {
	// Given
	router := chi.NewRouter()
	login := http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		writer.WriteHeader(http.StatusFound)
	})
	ui := http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		writer.WriteHeader(http.StatusOK)
	})
	mountAdmin(router, adminHandlers{login: login, callback: login, api: login, assets: ui, shell: ui})

	// When
	uiResponse := httptest.NewRecorder()
	router.ServeHTTP(uiResponse, httptest.NewRequest(http.MethodGet, "/admin/", nil))

	// Then
	if uiResponse.Code != http.StatusOK {
		t.Fatalf("expected UI status %d, got %d", http.StatusOK, uiResponse.Code)
	}
}

func TestMountAdmin_routesLoginSeparately(t *testing.T) {
	// Given
	router := chi.NewRouter()
	login := http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		writer.WriteHeader(http.StatusFound)
	})
	ui := http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		writer.WriteHeader(http.StatusOK)
	})
	mountAdmin(router, adminHandlers{login: login, callback: login, api: login, assets: ui, shell: ui})

	// When
	loginResponse := httptest.NewRecorder()
	router.ServeHTTP(loginResponse, httptest.NewRequest(http.MethodGet, "/admin/login", nil))

	// Then
	if loginResponse.Code != http.StatusFound {
		t.Fatalf("expected login status %d, got %d", http.StatusFound, loginResponse.Code)
	}
}

func TestMountAdmin_routesCallbackSeparately(t *testing.T) {
	// Given
	router := chi.NewRouter()
	login := http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		writer.WriteHeader(http.StatusFound)
	})
	callback := http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		writer.WriteHeader(http.StatusNoContent)
	})
	ui := http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		writer.WriteHeader(http.StatusOK)
	})
	mountAdmin(router, adminHandlers{login: login, callback: callback, api: login, assets: ui, shell: ui})

	// When
	response := httptest.NewRecorder()
	router.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/admin/oidc/callback", nil))

	// Then
	if response.Code != http.StatusNoContent {
		t.Fatalf("expected callback status %d, got %d", http.StatusNoContent, response.Code)
	}
}

func TestMountAdmin_routesCanonicalAPISeparately(t *testing.T) {
	// Given
	router := chi.NewRouter()
	api := http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		writer.WriteHeader(http.StatusAccepted)
	})
	ui := http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		writer.WriteHeader(http.StatusOK)
	})
	mountAdmin(router, adminHandlers{login: api, callback: api, api: api, assets: ui, shell: ui})

	// When
	response := httptest.NewRecorder()
	router.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/api/v1/me", nil))

	// Then
	if response.Code != http.StatusAccepted {
		t.Fatalf("expected API status %d, got %d", http.StatusAccepted, response.Code)
	}
}

func TestMountAdmin_doesNotRouteLegacyAPI(t *testing.T) {
	// Given
	router := chi.NewRouter()
	api := http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		writer.WriteHeader(http.StatusAccepted)
	})
	mountAdmin(router, adminHandlers{login: api, callback: api, api: api, assets: http.NotFoundHandler(), shell: http.NotFoundHandler()})

	// When
	response := httptest.NewRecorder()
	router.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/api/admin/me", nil))

	// Then
	if response.Code != http.StatusNotFound {
		t.Fatalf("expected legacy API status %d, got %d", http.StatusNotFound, response.Code)
	}
}
