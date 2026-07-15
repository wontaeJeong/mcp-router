package identity

import (
	"context"
	"strings"
)

// Identity is the trusted principal produced by a TokenValidator.
// Claims is a heterogeneous, request-scoped projection and must never be logged wholesale.
type Identity struct {
	Subject  string
	Issuer   string
	Audience any
	LoginID  string
	Username string
	Email    string
	Groups   []string
	Roles    []string
	Claims   map[string]any
}

type contextKey struct{}

// WithContext stores a validated identity for the lifetime of a request.
func WithContext(ctx context.Context, principal *Identity) context.Context {
	return context.WithValue(ctx, contextKey{}, principal)
}

// FromContext returns the validated request identity, when present.
func FromContext(ctx context.Context) (*Identity, bool) {
	principal, ok := ctx.Value(contextKey{}).(*Identity)
	return principal, ok
}

// ProjectClaims returns an independent, allowlisted JSON claim projection.
func ProjectClaims(source map[string]any, allowed []string, denied []string, allowAll bool) map[string]any {
	projected := map[string]any{}
	if allowAll {
		for key, value := range source {
			projected[key] = CopyJSONValue(value)
		}
	} else {
		for _, path := range allowed {
			if isDenied(path, denied) {
				continue
			}
			if value, ok := lookup(source, path); ok && value != nil {
				set(projected, path, CopyJSONValue(value))
			}
		}
	}
	for _, path := range denied {
		deletePath(projected, path)
	}
	return projected
}

// ProjectForRewrite returns an identity containing only rewrite-authorized values.
func ProjectForRewrite(source Identity, allowed []string, denied []string, allowAll bool) Identity {
	source.Claims = ProjectClaims(source.Claims, allowed, denied, allowAll)
	if isDenied("email", denied) {
		source.Email = ""
	}
	if isDenied("groups", denied) {
		source.Groups = nil
	}
	if isDenied("roles", denied) {
		source.Roles = nil
	}
	return source
}

// LookupClaim returns a copy of a projected custom claim.
func LookupClaim(claims map[string]any, path string) (any, bool) {
	value, ok := lookup(claims, path)
	if !ok || value == nil {
		return nil, false
	}
	return CopyJSONValue(value), true
}

// CopyJSONValue deep-copies JSON collections while preserving scalar types.
func CopyJSONValue(value any) any {
	switch typed := value.(type) {
	case []any:
		clone := make([]any, len(typed))
		for index, item := range typed {
			clone[index] = CopyJSONValue(item)
		}
		return clone
	case map[string]any:
		clone := make(map[string]any, len(typed))
		for key, item := range typed {
			clone[key] = CopyJSONValue(item)
		}
		return clone
	default:
		return value
	}
}

func isDenied(path string, denied []string) bool {
	for _, deniedPath := range denied {
		if path == deniedPath || strings.HasPrefix(path, deniedPath+".") || strings.HasPrefix(deniedPath, path+".") {
			return true
		}
	}
	return false
}

func lookup(values map[string]any, path string) (any, bool) {
	var value any = values
	for segment := range strings.SplitSeq(path, ".") {
		object, ok := value.(map[string]any)
		if !ok {
			return nil, false
		}
		value, ok = object[segment]
		if !ok {
			return nil, false
		}
	}
	return value, true
}

func set(values map[string]any, path string, value any) {
	segments := strings.Split(path, ".")
	for _, segment := range segments[:len(segments)-1] {
		next, ok := values[segment].(map[string]any)
		if !ok {
			next = map[string]any{}
			values[segment] = next
		}
		values = next
	}
	values[segments[len(segments)-1]] = value
}

func deletePath(values map[string]any, path string) {
	segments := strings.Split(path, ".")
	for _, segment := range segments[:len(segments)-1] {
		next, ok := values[segment].(map[string]any)
		if !ok {
			return
		}
		values = next
	}
	delete(values, segments[len(segments)-1])
}
