package main

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
	"net/url"
	"strings"
	"testing"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (roundTrip roundTripFunc) RoundTrip(request *http.Request) (*http.Response, error) {
	return roundTrip(request)
}

func TestAdminUIProxy_forwardsPrivateTarget_withoutBrowserOrIdentityHeaders(t *testing.T) {
	// Given
	proxyHandler, err := newAdminUIProxy(context.Background(), "http://10.0.0.8:8080")
	if err != nil {
		t.Fatalf("new private Admin UI proxy: %v", err)
	}
	proxy, ok := proxyHandler.(*httputil.ReverseProxy)
	if !ok {
		t.Fatalf("Admin UI proxy type = %T", proxyHandler)
	}
	var forwarded *http.Request
	proxy.Transport = roundTripFunc(func(request *http.Request) (*http.Response, error) {
		forwarded = request.Clone(request.Context())
		return &http.Response{StatusCode: http.StatusOK, Header: make(http.Header), Body: io.NopCloser(strings.NewReader("ok")), Request: request}, nil
	})
	request := httptest.NewRequest(http.MethodGet, "http://router.test/admin/assets/app.js?v=1", nil)
	request.Header.Set("Authorization", "Bearer browser-token")
	request.Header.Set("Cookie", "admin=session")
	request.Header.Set("X-MCP-Router-Subject", "spoofed")
	request.Header.Set("X-MCP-Router-Custom", "spoofed")
	request.Header.Set("Accept", "text/javascript")
	response := httptest.NewRecorder()

	// When
	proxy.ServeHTTP(response, request)

	// Then
	if response.Code != http.StatusOK || forwarded == nil {
		t.Fatalf("proxy response status = %d", response.Code)
	}
	if forwarded.URL.Host != "10.0.0.8:8080" || forwarded.URL.Path != request.URL.Path || forwarded.URL.RawQuery != request.URL.RawQuery {
		t.Fatalf("forwarded target = %s", forwarded.URL.Redacted())
	}
	if forwarded.Header.Get("Authorization") != "" || forwarded.Header.Get("Cookie") != "" ||
		forwarded.Header.Get("X-MCP-Router-Subject") != "" || forwarded.Header.Get("X-MCP-Router-Custom") != "" {
		t.Fatal("forwarded request retained a sensitive inbound header")
	}
	if forwarded.Header.Get("Accept") != "text/javascript" {
		t.Fatal("forwarded request dropped a safe header")
	}
}

func TestAdminUIProxy_marks_only_assets_immutable(t *testing.T) {
	proxyHandler, err := newAdminUIProxy(context.Background(), "https://8.8.8.8")
	if err != nil {
		t.Fatalf("new Admin UI proxy: %v", err)
	}
	proxy, ok := proxyHandler.(*httputil.ReverseProxy)
	if !ok {
		t.Fatalf("Admin UI proxy type = %T", proxyHandler)
	}

	for _, test := range []struct {
		name      string
		path      string
		wantCache string
	}{
		{name: "asset", path: "/admin/assets/app.js", wantCache: immutableAssetCacheControl},
		{name: "shell", path: "/admin/"},
	} {
		t.Run(test.name, func(t *testing.T) {
			response := &http.Response{Header: make(http.Header), Request: &http.Request{URL: &url.URL{Path: test.path}}}

			if err := proxy.ModifyResponse(response); err != nil {
				t.Fatalf("modify response: %v", err)
			}

			if response.Header.Get("Cache-Control") != test.wantCache {
				t.Fatalf("Cache-Control = %q, want %q", response.Header.Get("Cache-Control"), test.wantCache)
			}
		})
	}
}
