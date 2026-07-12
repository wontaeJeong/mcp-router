package admin

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/url"
	"regexp"
	"strings"
	"time"

	"mcp-router/apps/router/internal/rewrite"
	"mcp-router/apps/router/internal/routing"
)

var (
	ErrInvalidRequest = errors.New("admin: invalid request")
	slugPattern       = regexp.MustCompile(`^[a-z][a-z0-9-]{1,62}$`)
	uuidPattern       = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)
)

func validateRouteWrite(write RouteWrite, create bool) error {
	if !slugPattern.MatchString(write.Slug) || strings.TrimSpace(write.DisplayName) == "" || len(write.DisplayName) > 200 ||
		write.RequestTimeout < 100*time.Millisecond || write.RequestTimeout > 5*time.Minute ||
		(create && write.Version != 0) || (!create && write.Version < 1) {
		return ErrInvalidRequest
	}
	target, err := url.ParseRequestURI(write.UpstreamURL)
	if err != nil || (target.Scheme != "http" && target.Scheme != "https") || target.Host == "" || target.User != nil || target.Fragment != "" {
		return ErrInvalidRequest
	}
	if write.UpstreamAuthMode != routing.UpstreamAuthNone && write.UpstreamAuthMode != routing.UpstreamAuthStaticBearer && write.UpstreamAuthMode != routing.UpstreamAuthStaticHeaders {
		return ErrInvalidRequest
	}
	if write.UpstreamAuthMode == routing.UpstreamAuthNone {
		return validNoSecret(write)
	}
	if write.RemoveUpstreamSecret || (create && emptySecret(write.UpstreamSecret)) {
		return ErrInvalidRequest
	}
	if emptySecret(write.UpstreamSecret) {
		return nil
	}
	if write.UpstreamAuthMode == routing.UpstreamAuthStaticBearer {
		var value string
		if json.Unmarshal(write.UpstreamSecret, &value) != nil || value == "" {
			return ErrInvalidRequest
		}
		return nil
	}
	var headers map[string]string
	if json.Unmarshal(write.UpstreamSecret, &headers) != nil || len(headers) == 0 {
		return ErrInvalidRequest
	}
	return nil
}

func normalizeRouteUpdate(write RouteWrite, previous Route) (RouteWrite, error) {
	if write.UpstreamAuthMode == routing.UpstreamAuthNone {
		write.RemoveUpstreamSecret = true
		return write, nil
	}
	modeChanged := write.UpstreamAuthMode != previous.UpstreamAuthMode
	if emptySecret(write.UpstreamSecret) && (modeChanged || !previous.SecretConfigured) {
		return RouteWrite{}, ErrInvalidRequest
	}
	return write, nil
}

func validNoSecret(write RouteWrite) error {
	if !emptySecret(write.UpstreamSecret) {
		return ErrInvalidRequest
	}
	return nil
}

func emptySecret(secret json.RawMessage) bool {
	return len(secret) == 0 || bytes.Equal(bytes.TrimSpace(secret), []byte("null"))
}

func validateRuleWrite(write RewriteRuleWrite, context RewriteContext) error {
	if strings.TrimSpace(write.Name) == "" || len(write.Name) > 200 || write.Version < 0 || len(write.Operations) == 0 ||
		(!validMatcher(write.MatchMethod) || !validMatcher(write.MatchName)) {
		return ErrInvalidRequest
	}
	for _, operation := range write.Operations {
		if context.Validate(operation) != nil {
			return ErrInvalidRequest
		}
	}
	return nil
}

func validMatcher(value string) bool {
	return len(value) <= 200 && !strings.ContainsAny(value, "\r\n")
}

func ValidateRewriteOperation(operation rewrite.RewriteOperation) error {
	if err := rewrite.ValidateOperation(operation); err != nil {
		return err
	}
	if operation.Op != rewrite.OperationReplaceBody {
		return nil
	}
	var object map[string]json.RawMessage
	if json.Unmarshal(operation.Value, &object) == nil {
		return nil
	}
	var template string
	if json.Unmarshal(operation.Value, &template) == nil && strings.HasPrefix(template, "${") && strings.HasSuffix(template, "}") {
		return nil
	}
	return ErrInvalidRequest
}

func validUUID(value string) bool { return uuidPattern.MatchString(value) }
