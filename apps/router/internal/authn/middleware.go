package authn

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"strings"

	"mcp-router/apps/router/internal/identity"
)

type requestIDKey struct{}

// Middleware authenticates MCP bearer requests and removes untrusted credentials.
func Middleware(validator TokenValidator) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
			requestID, err := newRequestID()
			if err != nil {
				unauthorized(response)
				return
			}
			scrubRouterHeaders(request.Header)
			rawToken, ok := bearerToken(request)
			if !ok {
				unauthorized(response)
				return
			}
			principal, err := validator.Validate(request.Context(), rawToken)
			if err != nil {
				unauthorized(response)
				return
			}
			request.Header.Del("Authorization")
			ctx := context.WithValue(request.Context(), requestIDKey{}, requestID)
			request = request.WithContext(identity.WithContext(ctx, principal))
			next.ServeHTTP(response, request)
		})
	}
}

// RequestID returns the generated request identifier.
func RequestID(ctx context.Context) string {
	requestID, _ := ctx.Value(requestIDKey{}).(string)
	return requestID
}

func bearerToken(request *http.Request) (string, bool) {
	values := request.Header.Values("Authorization")
	if len(values) != 1 {
		return "", false
	}
	parts := strings.Fields(values[0])
	if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") || parts[1] == "" {
		return "", false
	}
	return parts[1], true
}

func scrubRouterHeaders(headers http.Header) {
	for name := range headers {
		if strings.HasPrefix(strings.ToLower(name), "x-mcp-router-") {
			headers.Del(name)
		}
	}
}

func newRequestID() (string, error) {
	bytes := make([]byte, 16)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return hex.EncodeToString(bytes), nil
}

func unauthorized(response http.ResponseWriter) {
	response.Header().Set("Content-Type", "application/json")
	response.Header().Set("WWW-Authenticate", `Bearer realm="mcp-router"`)
	response.WriteHeader(http.StatusUnauthorized)
	if err := json.NewEncoder(response).Encode(struct {
		Error string `json:"error"`
	}{Error: "unauthorized"}); err != nil {
		return
	}
}
