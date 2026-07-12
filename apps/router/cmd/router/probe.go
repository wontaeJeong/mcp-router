package main

import (
	"context"
	"crypto/tls"
	"fmt"
	"net/http"
	"net/http/httptrace"
	"net/url"
	"sync"
	"time"

	"mcp-router/apps/router/internal/admin"
	"mcp-router/apps/router/internal/security"
)

type policyProbe struct{ client *http.Client }

type probeState struct {
	mu           sync.Mutex
	tcpConnected bool
	tlsConnected bool
}

func newPolicyProbe(policy *security.Policy) policyProbe {
	return policyProbe{client: policy.HTTPClient(10 * time.Second)}
}

func (probe policyProbe) Probe(ctx context.Context, target *url.URL) (admin.ConnectionResult, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodHead, target.String(), nil)
	if err != nil {
		return admin.ConnectionResult{ErrorCode: "invalid_upstream_url"}, fmt.Errorf("create connection test request: %w", err)
	}
	state := &probeState{}
	request = request.WithContext(httptrace.WithClientTrace(request.Context(), state.trace()))
	started := time.Now()
	response, err := probe.client.Do(request)
	result := state.result(time.Since(started))
	if err != nil {
		return result, fmt.Errorf("perform connection test: %w", err)
	}
	status := response.StatusCode
	result.HTTPResponded = true
	result.StatusCode = &status
	result.ContentType = response.Header.Get("Content-Type")
	if err := response.Body.Close(); err != nil {
		return result, fmt.Errorf("close connection test response: %w", err)
	}
	return result, nil
}

func (state *probeState) trace() *httptrace.ClientTrace {
	return &httptrace.ClientTrace{
		ConnectDone: func(_, _ string, err error) {
			if err == nil {
				state.mu.Lock()
				state.tcpConnected = true
				state.mu.Unlock()
			}
		},
		TLSHandshakeDone: func(_ tls.ConnectionState, err error) {
			if err == nil {
				state.mu.Lock()
				state.tlsConnected = true
				state.mu.Unlock()
			}
		},
	}
}

func (state *probeState) result(latency time.Duration) admin.ConnectionResult {
	state.mu.Lock()
	defer state.mu.Unlock()
	return admin.ConnectionResult{TCPConnected: state.tcpConnected, TLSConnected: state.tlsConnected, Latency: latency}
}
