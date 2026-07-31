package rewrite

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
)

const DefaultMaxBodyBytes = 2 * 1024 * 1024

type Config struct{ MaxBodyBytes int }

type engine struct {
	repository   Repository
	maxBodyBytes int
}

type emptyRepository struct{}

func (emptyRepository) ListEnabledByRouteID(context.Context, string) ([]RewriteRule, error) {
	return nil, nil
}

func NewEngine(repository Repository, configurations ...Config) Engine {
	if repository == nil {
		repository = emptyRepository{}
	}
	maxBodyBytes := DefaultMaxBodyBytes
	if len(configurations) > 0 && configurations[0].MaxBodyBytes > 0 {
		maxBodyBytes = configurations[0].MaxBodyBytes
	}
	return engine{repository: repository, maxBodyBytes: maxBodyBytes}
}

func (engine engine) Rewrite(ctx context.Context, request Request) (Result, error) {
	rules, err := engine.repository.ListEnabledByRouteID(ctx, request.Route.ID)
	if err != nil {
		return Result{}, fmt.Errorf("%w: %w", ErrRepository, err)
	}
	return preview(request, rules, engine.maxBodyBytes)
}

func Preview(request Request, rules []RewriteRule) (Result, error) {
	return preview(request, rules, DefaultMaxBodyBytes)
}

func preview(request Request, rules []RewriteRule, maxBodyBytes int) (Result, error) {
	if len(request.Body) > maxBodyBytes {
		return Result{}, ErrBodyTooLarge
	}
	value, err := decodeJSON(request.Body)
	if err != nil {
		return Result{}, ErrMalformedJSON
	}
	document, ok := value.(map[string]any)
	if !ok {
		return Result{}, ErrMalformedJSON
	}
	candidate, err := cloneValue(value)
	if err != nil {
		return Result{}, ErrMalformedJSON
	}
	orderedRules := append([]RewriteRule(nil), rules...)
	slices.SortFunc(orderedRules, compareRules)
	result := Result{Body: request.Body, MatchedRules: []string{}, Operations: []RewriteOperation{}, Warnings: []string{}}
	templates := templatesFor(request, document)
	for _, rule := range orderedRules {
		if !matches(rule, request, document) {
			continue
		}
		if err := ValidateRule(rule); err != nil {
			return Result{}, err
		}
		for _, operation := range rule.Operations {
			updated, err := applyOperation(candidate, operation, templates)
			if err != nil {
				return Result{}, err
			}
			candidate = updated
			result.Operations = append(result.Operations, operation)
		}
		result.MatchedRules = append(result.MatchedRules, rule.ID)
	}
	if len(result.MatchedRules) == 0 {
		return result, nil
	}
	body, err := json.Marshal(candidate)
	if err != nil {
		return Result{}, ErrMalformedJSON
	}
	if len(body) > maxBodyBytes {
		return Result{}, ErrBodyTooLarge
	}
	result.Body = body
	return result, nil
}

func compareRules(left, right RewriteRule) int {
	if left.Priority < right.Priority {
		return -1
	}
	if left.Priority > right.Priority {
		return 1
	}
	if order := left.CreatedAt.Compare(right.CreatedAt); order != 0 {
		return order
	}
	if left.ID < right.ID {
		return -1
	}
	if left.ID > right.ID {
		return 1
	}
	return 0
}

func matches(rule RewriteRule, request Request, document map[string]any) bool {
	if !rule.Enabled || (rule.RouteID != "" && rule.RouteID != request.Route.ID) {
		return false
	}
	method, _ := document["method"].(string)
	if rule.MatchMethod != "" && rule.MatchMethod != method {
		return false
	}
	params, _ := document["params"].(map[string]any)
	name, _ := params["name"].(string)
	return rule.MatchName == "" || rule.MatchName == name
}

func cloneValue(value any) (any, error) {
	body, err := json.Marshal(value)
	if err != nil {
		return nil, err
	}
	cloned, err := decodeJSON(body)
	if err != nil {
		return nil, err
	}
	return cloned, nil
}

func templatesFor(request Request, document map[string]any) templateValues {
	return templateValues{
		subject: request.Identity.Subject, issuer: request.Identity.Issuer, audience: request.Identity.Audience,
		loginID: request.Identity.LoginID, username: request.Identity.Username, email: request.Identity.Email,
		groups: request.Identity.Groups, roles: request.Identity.Roles, claims: request.Identity.Claims,
		requestID: document["id"], route: request.Route.Slug, traceID: request.RequestID,
	}
}

func applyOperation(document any, operation RewriteOperation, templates templateValues) (any, error) {
	if operation.Op == OperationDelete {
		path, err := parsePath(operation.Path)
		if err != nil {
			return nil, err
		}
		return deleteValue(document, path)
	}
	value, err := decodeJSON(operation.Value)
	if err != nil {
		return nil, ErrInvalidTemplate
	}
	expanded, err := templates.expand(value)
	if err != nil {
		return nil, err
	}
	if operation.Op == OperationReplaceBody {
		if _, ok := expanded.(map[string]any); !ok {
			return nil, ErrInvalidTemplate
		}
		return expanded, nil
	}
	path, err := parsePath(operation.Path)
	if err != nil {
		return nil, err
	}
	return setValue(document, path, expanded)
}
