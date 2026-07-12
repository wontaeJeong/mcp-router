package authn

import (
	"regexp"
	"strings"

	"mcp-router/apps/router/internal/identity"
)

var claimSegment = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_-]*$`)

func validClaimPath(path string) bool {
	if path == "" {
		return false
	}
	for segment := range strings.SplitSeq(path, ".") {
		if !claimSegment.MatchString(segment) {
			return false
		}
	}
	return true
}

func claimValue(claims map[string]any, path string) (any, bool) {
	var value any = claims
	for segment := range strings.SplitSeq(path, ".") {
		values, ok := value.(map[string]any)
		if !ok {
			return nil, false
		}
		value, ok = values[segment]
		if !ok {
			return nil, false
		}
	}
	return value, true
}

func projectClaims(claims map[string]any, config Config) map[string]any {
	return identity.ProjectClaims(claims, config.RewriteAllowedClaims, config.RewriteDeniedClaims, config.RewriteAllowAllClaims)
}
