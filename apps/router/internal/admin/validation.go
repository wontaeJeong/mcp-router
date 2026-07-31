package admin

import (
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
	slugPattern       = regexp.MustCompile(`^[a-z][a-z0-9-]{0,62}$`)
	uuidPattern       = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)
	reservedSlugs     = map[string]struct{}{
		"admin": {}, "api": {}, "healthz": {}, "readyz": {}, "metrics": {},
		"debug": {}, "static": {}, "assets": {}, "v1": {}, ".well-known": {},
	}
	forbiddenStaticHeaders = map[string]struct{}{
		"connection": {}, "keep-alive": {}, "proxy-authenticate": {}, "proxy-authorization": {},
		"te": {}, "trailer": {}, "transfer-encoding": {}, "upgrade": {},
	}
)

func validateRouteWrite(write RouteWrite, create bool) error {
	if !validRouteSlug(write.Slug) || strings.TrimSpace(write.DisplayName) == "" || len(write.DisplayName) > 200 ||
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
	if write.RemoveUpstreamSecret || (create && write.UpstreamSecret == nil) {
		return ErrInvalidRequest
	}
	if write.UpstreamSecret == nil {
		return nil
	}
	if write.UpstreamAuthMode == routing.UpstreamAuthStaticBearer {
		if write.UpstreamSecret.BearerToken == nil || *write.UpstreamSecret.BearerToken == "" ||
			strings.ContainsAny(*write.UpstreamSecret.BearerToken, "\r\n\x00") || write.UpstreamSecret.Headers != nil {
			return ErrInvalidRequest
		}
		return nil
	}
	if write.UpstreamSecret.BearerToken != nil || len(write.UpstreamSecret.Headers) == 0 {
		return ErrInvalidRequest
	}
	for name, value := range write.UpstreamSecret.Headers {
		lowerName := strings.ToLower(name)
		_, forbidden := forbiddenStaticHeaders[lowerName]
		if !validHeaderName(name) || forbidden || strings.HasPrefix(lowerName, "x-mcp-router-") ||
			value == "" || strings.ContainsAny(value, "\r\n\x00") {
			return ErrInvalidRequest
		}
	}
	return nil
}

func normalizeRouteUpdate(write RouteWrite, previous Route) (RouteWrite, error) {
	if write.UpstreamAuthMode == routing.UpstreamAuthNone {
		write.RemoveUpstreamSecret = true
		return write, nil
	}
	modeChanged := write.UpstreamAuthMode != previous.UpstreamAuthMode
	if write.UpstreamSecret == nil && (modeChanged || !previous.SecretConfigured) {
		return RouteWrite{}, ErrInvalidRequest
	}
	return write, nil
}

func validNoSecret(write RouteWrite) error {
	if write.UpstreamSecret != nil {
		return ErrInvalidRequest
	}
	return nil
}

func validRouteSlug(slug string) bool {
	if !slugPattern.MatchString(slug) {
		return false
	}
	_, reserved := reservedSlugs[slug]
	return !reserved
}

func validHeaderName(name string) bool {
	if name == "" {
		return false
	}
	for index := range len(name) {
		character := name[index]
		if ('a' <= character && character <= 'z') || ('A' <= character && character <= 'Z') ||
			('0' <= character && character <= '9') || strings.ContainsRune("!#$%&'*+-.^_`|~", rune(character)) {
			continue
		}
		return false
	}
	return true
}

func validateRuleWrite(write RewriteRuleWrite, context RewriteContext) error {
	if strings.TrimSpace(write.Name) == "" || len(write.Name) > 200 || write.Priority < 0 || write.Priority > 1_000_000 || write.Version < 0 || len(write.Operations) == 0 ||
		(!validMatcher(write.MatchMethod) || !validMatcher(write.MatchName)) {
		return ErrInvalidRequest
	}
	if err := rewrite.ValidateRule(rewrite.RewriteRule{Operations: write.Operations}); err != nil {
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
