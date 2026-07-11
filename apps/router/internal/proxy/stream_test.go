package proxy

import (
	"bufio"
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"sync"
	"testing"
	"time"

	"mcp-router/apps/router/internal/identity"
	"mcp-router/apps/router/internal/rewrite"
	"mcp-router/apps/router/internal/routing"
)

func TestForwarder_flushesSSEWithoutBuffering(t *testing.T) {
	// Given
	release := make(chan struct{})
	var releaseOnce sync.Once
	t.Cleanup(func() { releaseOnce.Do(func() { close(release) }) })
	upstream := httptest.NewServer(http.HandlerFunc(func(response http.ResponseWriter, _ *http.Request) {
		response.Header().Set("Content-Type", "text/event-stream")
		if _, err := response.Write([]byte("data: first\n\n")); err != nil {
			return
		}
		flusher, ok := response.(http.Flusher)
		if !ok {
			return
		}
		flusher.Flush()
		<-release
		if _, err := response.Write([]byte("data: second\n\n")); err != nil {
			return
		}
	}))
	defer upstream.Close()
	forwarder := newTestForwarder(t, nil)
	frontend := httptest.NewServer(http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		forwarder.Forward(request.Context(), response, Request{HTTPRequest: request, Route: routing.Route{UpstreamURL: upstream.URL, UpstreamAuthMode: routing.UpstreamAuthNone}})
	}))
	defer frontend.Close()

	// When
	response, err := frontend.Client().Get(frontend.URL)
	if err != nil {
		t.Fatalf("GET proxy: %v", err)
	}
	defer response.Body.Close()
	line, err := bufio.NewReader(response.Body).ReadString('\n')

	// Then
	if err != nil || line != "data: first\n" {
		t.Fatalf("first SSE line = %q, error = %v", line, err)
	}
	releaseOnce.Do(func() { close(release) })
}

func TestForwarder_propagatesClientCancellation(t *testing.T) {
	// Given
	started := make(chan struct{})
	canceled := make(chan struct{})
	upstream := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, request *http.Request) {
		close(started)
		<-request.Context().Done()
		close(canceled)
	}))
	defer upstream.Close()
	forwarder := newTestForwarder(t, nil)
	frontend := httptest.NewServer(http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		forwarder.Forward(request.Context(), response, Request{HTTPRequest: request, Route: routing.Route{UpstreamURL: upstream.URL, UpstreamAuthMode: routing.UpstreamAuthNone}})
	}))
	defer frontend.Close()
	ctx, cancel := context.WithCancel(context.Background())
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, frontend.URL, nil)
	if err != nil {
		t.Fatalf("new request: %v", err)
	}
	done := make(chan error, 1)
	go func() {
		response, requestErr := frontend.Client().Do(request)
		if response != nil {
			if closeErr := response.Body.Close(); requestErr == nil {
				requestErr = closeErr
			}
		}
		done <- requestErr
	}()
	<-started

	// When
	cancel()

	// Then
	select {
	case <-canceled:
	case <-time.After(time.Second):
		t.Fatal("upstream request context was not canceled")
	}
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("client request did not return after cancellation")
	}
}

func TestForwarder_replacesInboundAuthorizationWithRouteCredential(t *testing.T) {
	// Given
	seen := make(chan http.Header, 1)
	upstream := httptest.NewServer(http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		seen <- request.Header.Clone()
		response.WriteHeader(http.StatusNoContent)
	}))
	defer upstream.Close()
	forwarder := forwarder{
		policy: testPolicy{validate: func(context.Context, *url.URL) error { return nil }}, transport: &http.Transport{},
		credentials: credentialFunc(func(context.Context, routing.Route) (Credentials, error) {
			return Credentials{BearerToken: "route-token"}, nil
		}),
		maxBodyBytes: rewrite.DefaultMaxBodyBytes,
	}
	request := httptest.NewRequest(http.MethodGet, "/mcp/example", nil)
	request.Header.Set("Authorization", "Bearer client-token")
	request.Header.Set("Connection", "Authorization, X-MCP-Router-Subject")
	response := httptest.NewRecorder()

	// When
	forwarder.Forward(context.Background(), response, Request{HTTPRequest: request, Route: routing.Route{UpstreamURL: upstream.URL, UpstreamAuthMode: routing.UpstreamAuthStaticBearer}, Identity: identity.Identity{Subject: "subject-1"}})

	// Then
	headers := <-seen
	if headers.Get("Authorization") != "Bearer route-token" || headers.Get("X-MCP-Router-Subject") != "subject-1" {
		t.Fatalf("upstream headers = %v", headers)
	}
}

func TestForwarder_appliesStaticHeadersWithoutOverridingTrustedIdentity(t *testing.T) {
	// Given
	seen := make(chan http.Header, 1)
	upstream := httptest.NewServer(http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		seen <- request.Header.Clone()
		response.WriteHeader(http.StatusNoContent)
	}))
	defer upstream.Close()
	forwarder := forwarder{
		policy: testPolicy{validate: func(context.Context, *url.URL) error { return nil }}, transport: &http.Transport{},
		credentials: credentialFunc(func(context.Context, routing.Route) (Credentials, error) {
			return Credentials{Headers: http.Header{"X-Upstream-Key": {"secret"}}}, nil
		}),
		maxBodyBytes: rewrite.DefaultMaxBodyBytes,
	}
	request := httptest.NewRequest(http.MethodGet, "/mcp/example", nil)
	request.Header.Set("Connection", "X-Upstream-Key, X-MCP-Router-Subject")
	response := httptest.NewRecorder()

	// When
	forwarder.Forward(context.Background(), response, Request{HTTPRequest: request, Route: routing.Route{UpstreamURL: upstream.URL, UpstreamAuthMode: routing.UpstreamAuthStaticHeaders}, Identity: identity.Identity{Subject: "subject-1"}})

	// Then
	headers := <-seen
	if headers.Get("X-Upstream-Key") != "secret" || headers.Get("X-MCP-Router-Subject") != "subject-1" {
		t.Fatalf("upstream headers = %v", headers)
	}
}

type credentialFunc func(context.Context, routing.Route) (Credentials, error)

func (fn credentialFunc) Credentials(ctx context.Context, route routing.Route) (Credentials, error) {
	return fn(ctx, route)
}
