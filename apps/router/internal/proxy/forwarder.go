package proxy

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"

	"mcp-router/apps/router/internal/rewrite"
	"mcp-router/apps/router/internal/routing"
	"mcp-router/apps/router/internal/security"
)

type CredentialProvider interface {
	Credentials(ctx context.Context, route routing.Route) (Credentials, error)
}

type Credentials struct {
	BearerToken string
	Headers     http.Header
}

type Config struct {
	Policy       *security.Policy
	Rewriter     rewrite.Engine
	Credentials  CredentialProvider
	MaxBodyBytes int64
}

type forwarder struct {
	policy       security.UpstreamPolicy
	transport    http.RoundTripper
	rewriter     rewrite.Engine
	credentials  CredentialProvider
	maxBodyBytes int64
}

func NewForwarder(config Config) (Forwarder, error) {
	if config.Policy == nil {
		return nil, errors.New("upstream policy is required")
	}
	transport := config.Policy.Transport()
	maxBodyBytes := config.MaxBodyBytes
	if maxBodyBytes <= 0 {
		maxBodyBytes = rewrite.DefaultMaxBodyBytes
	}
	return forwarder{policy: config.Policy, transport: transport, rewriter: config.Rewriter, credentials: config.Credentials, maxBodyBytes: maxBodyBytes}, nil
}

func (forwarder forwarder) Forward(ctx context.Context, response http.ResponseWriter, request Request) {
	target, err := url.Parse(request.Route.UpstreamURL)
	if err != nil || forwarder.policy.ValidateURL(ctx, target) != nil {
		http.Error(response, "invalid upstream", http.StatusBadGateway)
		return
	}
	forwarded, cancel := requestWithTimeout(ctx, request)
	if cancel != nil {
		defer cancel()
	}
	if err := forwarder.rewrite(forwarded, request); err != nil {
		status := http.StatusBadRequest
		switch {
		case errors.Is(err, rewrite.ErrBodyTooLarge):
			status = http.StatusRequestEntityTooLarge
		case errors.Is(err, rewrite.ErrRepository):
			status = http.StatusBadGateway
		}
		http.Error(response, "invalid request body", status)
		return
	}
	credentials, err := forwarder.loadCredentials(forwarded.Context(), request.Route)
	if err != nil {
		http.Error(response, "upstream unavailable", http.StatusBadGateway)
		return
	}
	scrubInboundCredentials(forwarded.Header)
	proxy := &httputil.ReverseProxy{
		Transport:     forwarder.transport,
		FlushInterval: -1,
		Rewrite: func(outbound *httputil.ProxyRequest) {
			forwarder.direct(outbound, target)
			scrubInboundCredentials(outbound.Out.Header)
			applyCredentials(outbound.Out.Header, request.Route.UpstreamAuthMode, credentials)
			injectTrustedHeaders(outbound.Out.Header, request)
		},
		ErrorHandler: func(writer http.ResponseWriter, _ *http.Request, proxyErr error) {
			status := http.StatusBadGateway
			if errors.Is(proxyErr, context.DeadlineExceeded) || errors.Is(forwarded.Context().Err(), context.DeadlineExceeded) {
				status = http.StatusGatewayTimeout
			}
			http.Error(writer, http.StatusText(status), status)
		},
	}
	proxy.ServeHTTP(response, forwarded)
}

func (forwarder forwarder) rewrite(forwarded *http.Request, request Request) error {
	if forwarder.rewriter == nil || forwarded.Method != http.MethodPost || !isJSON(forwarded.Header.Get("Content-Type")) {
		return nil
	}
	body, err := io.ReadAll(io.LimitReader(forwarded.Body, forwarder.maxBodyBytes+1))
	if err != nil {
		return fmt.Errorf("read request body: %w", err)
	}
	if len(body) > int(forwarder.maxBodyBytes) {
		return rewrite.ErrBodyTooLarge
	}
	result, err := forwarder.rewriter.Rewrite(forwarded.Context(), rewrite.Request{Body: body, Identity: request.Identity, Route: request.Route, RequestID: request.RequestID})
	if err != nil {
		return fmt.Errorf("rewrite request: %w", err)
	}
	forwarded.Body = io.NopCloser(bytes.NewReader(result.Body))
	forwarded.ContentLength = int64(len(result.Body))
	forwarded.Header.Set("Content-Length", fmt.Sprint(len(result.Body)))
	return nil
}

func (forwarder forwarder) direct(outbound *httputil.ProxyRequest, target *url.URL) {
	outbound.SetURL(target)
	outbound.Out.URL.Path = target.Path
	outbound.Out.URL.RawPath = target.RawPath
	outbound.Out.URL.RawQuery = joinQuery(target.RawQuery, outbound.In.URL.RawQuery)
	outbound.Out.Host = target.Host
}

func joinQuery(targetQuery string, requestQuery string) string {
	if targetQuery == "" {
		return requestQuery
	}
	if requestQuery == "" {
		return targetQuery
	}
	return targetQuery + "&" + requestQuery
}

func (forwarder forwarder) loadCredentials(ctx context.Context, route routing.Route) (Credentials, error) {
	if route.UpstreamAuthMode == routing.UpstreamAuthNone {
		return Credentials{}, nil
	}
	if forwarder.credentials == nil {
		return Credentials{}, errors.New("credential provider is required")
	}
	credentials, err := forwarder.credentials.Credentials(ctx, route)
	if err != nil {
		return Credentials{}, fmt.Errorf("load upstream credentials: %w", err)
	}
	switch route.UpstreamAuthMode {
	case routing.UpstreamAuthStaticBearer:
		if credentials.BearerToken == "" || strings.ContainsAny(credentials.BearerToken, "\r\n\x00") {
			return Credentials{}, errors.New("static bearer credential is invalid")
		}
	case routing.UpstreamAuthStaticHeaders:
		for name, values := range credentials.Headers {
			if isHopByHopHeader(name) || strings.HasPrefix(strings.ToLower(name), "x-mcp-router-") {
				return Credentials{}, errors.New("static header name is forbidden")
			}
			for _, value := range values {
				if strings.ContainsAny(value, "\r\n\x00") {
					return Credentials{}, errors.New("static header value is invalid")
				}
			}
		}
	default:
		return Credentials{}, errors.New("unknown upstream authentication mode")
	}
	return credentials, nil
}

func applyCredentials(headers http.Header, mode routing.UpstreamAuthMode, credentials Credentials) {
	switch mode {
	case routing.UpstreamAuthStaticBearer:
		headers.Set("Authorization", "Bearer "+credentials.BearerToken)
	case routing.UpstreamAuthStaticHeaders:
		for name, values := range credentials.Headers {
			headers.Del(name)
			for _, value := range values {
				headers.Add(name, value)
			}
		}
	}
}

func requestWithTimeout(ctx context.Context, request Request) (*http.Request, context.CancelFunc) {
	if request.Route.RequestTimeout <= 0 {
		return request.HTTPRequest.Clone(ctx), nil
	}
	timed, cancel := context.WithTimeout(ctx, request.Route.RequestTimeout)
	return request.HTTPRequest.Clone(timed), cancel
}

func isJSON(contentType string) bool {
	mediaType, _, err := mime.ParseMediaType(contentType)
	return err == nil && (mediaType == "application/json" || strings.HasSuffix(mediaType, "+json"))
}
