package rewrite

import (
	"encoding/json"
	"regexp"
	"strconv"
	"strings"

	"mcp-router/apps/router/internal/identity"
)

var templatePattern = regexp.MustCompile(`\$\{([^{}]+)\}`)

func validateTemplates(value any) error {
	switch typed := value.(type) {
	case string:
		return validateTemplateString(typed)
	case []any:
		for _, item := range typed {
			if err := validateTemplates(item); err != nil {
				return err
			}
		}
	case map[string]any:
		for _, item := range typed {
			if err := validateTemplates(item); err != nil {
				return err
			}
		}
	}
	return nil
}

func validateTemplateString(value string) error {
	matches := templatePattern.FindAllStringSubmatchIndex(value, -1)
	if strings.Contains(templatePattern.ReplaceAllString(value, ""), "${") {
		return ErrInvalidTemplate
	}
	for _, match := range matches {
		name := value[match[2]:match[3]]
		if !knownTemplate(name) {
			return ErrInvalidTemplate
		}
	}
	return nil
}

func knownTemplate(name string) bool {
	switch name {
	case "identity.sub", "identity.issuer", "identity.audience", "identity.loginid", "identity.username", "identity.email", "identity.groups", "identity.roles", "request.id", "request.route", "request.request_id":
		return true
	}
	return strings.HasPrefix(name, "claims.") && validClaimPath(strings.TrimPrefix(name, "claims."))
}

func validClaimPath(path string) bool {
	if path == "" {
		return false
	}
	for segment := range strings.SplitSeq(path, ".") {
		if segment == "" || !(segment[0] == '_' || segment[0] >= 'a' && segment[0] <= 'z' || segment[0] >= 'A' && segment[0] <= 'Z') {
			return false
		}
		for _, character := range segment {
			if !(character == '_' || character == '-' || character >= 'a' && character <= 'z' || character >= 'A' && character <= 'Z' || character >= '0' && character <= '9') {
				return false
			}
		}
	}
	return true
}

type templateValues struct {
	subject   string
	issuer    string
	audience  any
	loginID   string
	username  string
	email     string
	groups    []string
	roles     []string
	claims    map[string]any
	requestID any
	route     string
	traceID   string
}

func (values templateValues) expand(value any) (any, error) {
	switch typed := value.(type) {
	case string:
		return values.expandString(typed)
	case []any:
		result := make([]any, len(typed))
		for index, item := range typed {
			expanded, err := values.expand(item)
			if err != nil {
				return nil, err
			}
			result[index] = expanded
		}
		return result, nil
	case map[string]any:
		result := make(map[string]any, len(typed))
		for key, item := range typed {
			expanded, err := values.expand(item)
			if err != nil {
				return nil, err
			}
			result[key] = expanded
		}
		return result, nil
	default:
		return value, nil
	}
}

func (values templateValues) expandString(value string) (any, error) {
	if err := validateTemplateString(value); err != nil {
		return nil, err
	}
	matches := templatePattern.FindAllStringSubmatchIndex(value, -1)
	if len(matches) == 0 {
		return value, nil
	}
	if len(matches) == 1 && matches[0][0] == 0 && matches[0][1] == len(value) {
		return values.value(value[matches[0][2]:matches[0][3]])
	}
	var builder strings.Builder
	last := 0
	for _, match := range matches {
		builder.WriteString(value[last:match[0]])
		expanded, err := values.scalar(value[match[2]:match[3]])
		if err != nil {
			return nil, err
		}
		builder.WriteString(expanded)
		last = match[1]
	}
	builder.WriteString(value[last:])
	return builder.String(), nil
}

func (values templateValues) value(name string) (any, error) {
	switch name {
	case "identity.sub":
		return values.subject, nil
	case "identity.loginid":
		return values.loginID, nil
	case "identity.issuer":
		return values.issuer, nil
	case "identity.audience":
		return identity.CopyJSONValue(values.audience), nil
	case "identity.groups":
		return stringsToJSON(values.groups), nil
	case "identity.roles":
		return stringsToJSON(values.roles), nil
	case "identity.username":
		return values.username, nil
	case "identity.email":
		return values.email, nil
	case "request.id":
		return values.requestID, nil
	case "request.route":
		return values.route, nil
	case "request.request_id":
		return values.traceID, nil
	}
	if path, found := strings.CutPrefix(name, "claims."); found {
		if value, ok := identity.LookupClaim(values.claims, path); ok {
			return identity.CopyJSONValue(value), nil
		}
	}
	return nil, ErrInvalidTemplate
}

func stringsToJSON(values []string) []any {
	result := make([]any, len(values))
	for index, value := range values {
		result[index] = value
	}
	return result
}

func (values templateValues) scalar(name string) (string, error) {
	value, err := values.value(name)
	if err != nil {
		return "", err
	}
	switch typed := value.(type) {
	case string:
		return typed, nil
	case json.Number:
		return typed.String(), nil
	case bool:
		return strconv.FormatBool(typed), nil
	}
	encoded, err := json.Marshal(value)
	if err != nil {
		return "", ErrInvalidTemplate
	}
	return string(encoded), nil
}
