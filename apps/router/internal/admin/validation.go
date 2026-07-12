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
	mcpNamePattern    = regexp.MustCompile(`^[a-z][a-z0-9-]{0,62}$`)
	uuidPattern       = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)
)

func validateRouteWrite(write RouteWrite, create bool) error {
	if !validMCPName(write.Slug) || strings.TrimSpace(write.DisplayName) == "" || len(write.DisplayName) > 200 ||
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

func validMCPName(value string) bool {
	if !mcpNamePattern.MatchString(value) {
		return false
	}
	_, reserved := map[string]struct{}{
		"admin": {}, "api": {}, "healthz": {}, "readyz": {}, "metrics": {},
		"debug": {}, "static": {}, "assets": {}, "v1": {}, ".well-known": {},
	}[value]
	return !reserved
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

func validateRuleWrite(write RewriteRuleWrite) error {
	if strings.TrimSpace(write.Name) == "" || len(write.Name) > 200 || write.Version < 0 || len(write.Operations) == 0 ||
		(!validMatcher(write.MatchMethod) || !validMatcher(write.MatchName)) {
		return ErrInvalidRequest
	}
	for _, operation := range write.Operations {
		if !validRuleOperation(operation) {
			return ErrInvalidRequest
		}
	}
	return nil
}

func validMatcher(value string) bool {
	return len(value) <= 200 && !strings.ContainsAny(value, "\r\n")
}

func validRuleOperation(operation rewrite.RewriteOperation) bool {
	if (operation.Op != rewrite.OperationSet && operation.Op != rewrite.OperationDelete) || !validParamsPointer(operation.Path) {
		return false
	}
	if operation.Op == rewrite.OperationDelete {
		return len(operation.Value) == 0
	}
	if len(operation.Value) == 0 || !json.Valid(operation.Value) {
		return false
	}
	return validTemplateValue(operation.Value)
}

func validParamsPointer(path string) bool {
	if path != "/params" && !strings.HasPrefix(path, "/params/") {
		return false
	}
	for token := range strings.SplitSeq(path[1:], "/") {
		for index := 0; index < len(token); index++ {
			if token[index] == '~' && (index+1 == len(token) || (token[index+1] != '0' && token[index+1] != '1')) {
				return false
			}
		}
	}
	return true
}

func validTemplateValue(value json.RawMessage) bool {
	var stringValue string
	if json.Unmarshal(value, &stringValue) != nil {
		return true
	}
	if !strings.Contains(stringValue, "${") {
		return true
	}
	allowed := map[string]struct{}{"${identity.sub}": {}, "${identity.loginid}": {}, "${identity.issuer}": {}, "${identity.groups}": {}, "${request.mcp_name}": {}, "${request.request_id}": {}}
	_, ok := allowed[stringValue]
	return ok
}

func validUUID(value string) bool { return uuidPattern.MatchString(value) }
