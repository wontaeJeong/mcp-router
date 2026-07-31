package admin

import (
	"encoding/json"
	"net/http"
	"sort"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"

	"mcp-router/apps/router/internal/rewrite"
)

func (handler *HTTPHandler) listRules(writer http.ResponseWriter, request *http.Request) {
	if _, err := handler.dependencies.Sessions.Authenticate(request.Context(), request); err != nil {
		writeSessionProblem(writer, request, err)
		return
	}
	routeID := chi.URLParam(request, "id")
	if !validUUID(routeID) {
		writeProblem(writer, request, http.StatusBadRequest, "invalid_request")
		return
	}
	if _, err := handler.dependencies.Routes.Get(request.Context(), routeID); err != nil {
		writeRepositoryProblem(writer, request, err)
		return
	}
	rules, err := handler.dependencies.Rules.ListByRouteID(request.Context(), routeID)
	if err != nil {
		writeRepositoryProblem(writer, request, err)
		return
	}
	writeJSON(writer, http.StatusOK, mapRules(rules))
}

func (handler *HTTPHandler) createRule(writer http.ResponseWriter, request *http.Request) {
	authentication, ok := handler.readStateChange(writer, request)
	if !ok {
		return
	}
	routeID := chi.URLParam(request, "id")
	write, err := decodeRuleWrite(request)
	write.RouteID = routeID
	if !validUUID(routeID) || err != nil {
		writeProblem(writer, request, http.StatusBadRequest, "invalid_request")
		return
	}
	if validateRuleWrite(write, handler.dependencies.RewriteContext) != nil {
		writeProblem(writer, request, http.StatusUnprocessableEntity, "invalid_configuration")
		return
	}
	if _, err := handler.dependencies.Routes.Get(request.Context(), routeID); err != nil {
		writeRepositoryProblem(writer, request, err)
		return
	}
	rule, err := handler.dependencies.Rules.Create(request.Context(), write)
	if err != nil {
		writeRepositoryProblem(writer, request, err)
		return
	}
	response := mapRule(rule)
	if err := handler.appendAudit(request.Context(), toAdminIdentity(authentication), "rewrite_rule.create", "rewrite_rule", rule.ID, requestID(request), nil, auditJSON(response)); err != nil {
		writeProblem(writer, request, http.StatusInternalServerError, "internal_error")
		return
	}
	writeJSON(writer, http.StatusCreated, response)
}

func (handler *HTTPHandler) updateRule(writer http.ResponseWriter, request *http.Request) {
	authentication, ok := handler.readStateChange(writer, request)
	if !ok {
		return
	}
	routeID, ruleID := chi.URLParam(request, "id"), chi.URLParam(request, "ruleID")
	write, err := decodeRuleWrite(request)
	write.ID, write.RouteID = ruleID, routeID
	if !validUUID(routeID) || !validUUID(ruleID) || err != nil {
		writeProblem(writer, request, http.StatusBadRequest, "invalid_request")
		return
	}
	if validateRuleWrite(write, handler.dependencies.RewriteContext) != nil {
		writeProblem(writer, request, http.StatusUnprocessableEntity, "invalid_configuration")
		return
	}
	before, err := handler.dependencies.Rules.Get(request.Context(), routeID, ruleID)
	if err != nil {
		writeRepositoryProblem(writer, request, err)
		return
	}
	rule, err := handler.dependencies.Rules.Update(request.Context(), write)
	if err != nil {
		writeRepositoryProblem(writer, request, err)
		return
	}
	response := mapRule(rule)
	if err := handler.appendAudit(request.Context(), toAdminIdentity(authentication), "rewrite_rule.update", "rewrite_rule", ruleID, requestID(request), auditJSON(mapRule(before)), auditJSON(response)); err != nil {
		writeProblem(writer, request, http.StatusInternalServerError, "internal_error")
		return
	}
	writeJSON(writer, http.StatusOK, response)
}

func (handler *HTTPHandler) deleteRule(writer http.ResponseWriter, request *http.Request) {
	authentication, ok := handler.readStateChange(writer, request)
	if !ok {
		return
	}
	routeID, ruleID := chi.URLParam(request, "id"), chi.URLParam(request, "ruleID")
	version, err := positiveInt64(request.URL.Query().Get("version"))
	if !validUUID(routeID) || !validUUID(ruleID) || err != nil {
		writeProblem(writer, request, http.StatusBadRequest, "invalid_request")
		return
	}
	before, err := handler.dependencies.Rules.Get(request.Context(), routeID, ruleID)
	if err != nil {
		writeRepositoryProblem(writer, request, err)
		return
	}
	if err := handler.dependencies.Rules.Delete(request.Context(), routeID, ruleID, version); err != nil {
		writeRepositoryProblem(writer, request, err)
		return
	}
	if err := handler.appendAudit(request.Context(), toAdminIdentity(authentication), "rewrite_rule.delete", "rewrite_rule", ruleID, requestID(request), auditJSON(mapRule(before)), nil); err != nil {
		writeProblem(writer, request, http.StatusInternalServerError, "internal_error")
		return
	}
	writer.WriteHeader(http.StatusNoContent)
}

type ruleWriteRequest struct {
	Name       string             `json:"name"`
	Enabled    bool               `json:"enabled"`
	Priority   int                `json:"priority"`
	Match      ruleMatchRequest   `json:"match"`
	Operations []operationRequest `json:"operations"`
	Version    int64              `json:"version"`
}
type ruleMatchRequest struct {
	Method string `json:"method"`
	Name   string `json:"name"`
}
type operationRequest struct {
	Op    rewrite.OperationType `json:"op"`
	Path  string                `json:"path"`
	Value json.RawMessage       `json:"value"`
}

func decodeRuleWrite(request *http.Request) (RewriteRuleWrite, error) {
	var body ruleWriteRequest
	if err := decodeJSON(request, &body); err != nil {
		return RewriteRuleWrite{}, err
	}
	operations := make([]rewrite.RewriteOperation, len(body.Operations))
	for index, operation := range body.Operations {
		operations[index] = rewrite.RewriteOperation{Op: operation.Op, Path: operation.Path, Value: operation.Value}
	}
	return RewriteRuleWrite{Name: strings.TrimSpace(body.Name), Enabled: body.Enabled, Priority: body.Priority, MatchMethod: body.Match.Method, MatchName: body.Match.Name, Operations: operations, Version: body.Version}, nil
}

type operationResponse struct {
	Op    rewrite.OperationType `json:"op"`
	Path  string                `json:"path"`
	Value json.RawMessage       `json:"value,omitempty"`
}
type ruleResponse struct {
	ID         string              `json:"id"`
	MCPID      string              `json:"mcpId"`
	Name       string              `json:"name"`
	Enabled    bool                `json:"enabled"`
	Priority   int                 `json:"priority"`
	Match      ruleMatchRequest    `json:"match"`
	Operations []operationResponse `json:"operations"`
	Version    int64               `json:"version"`
	CreatedAt  time.Time           `json:"createdAt"`
	UpdatedAt  time.Time           `json:"updatedAt"`
	UsedClaims []string            `json:"usedClaims"`
}

func mapRule(rule RewriteRule) ruleResponse {
	operations := make([]operationResponse, len(rule.Operations))
	for index, operation := range rule.Operations {
		operations[index] = operationResponse{Op: operation.Op, Path: operation.Path, Value: operation.Value}
	}
	return ruleResponse{ID: rule.ID, MCPID: rule.RouteID, Name: rule.Name, Enabled: rule.Enabled, Priority: rule.Priority, Match: ruleMatchRequest{Method: rule.MatchMethod, Name: rule.MatchName}, Operations: operations, Version: rule.Version, CreatedAt: rule.CreatedAt, UpdatedAt: rule.UpdatedAt, UsedClaims: usedClaims(rule.Operations)}
}
func mapRules(rules []RewriteRule) []ruleResponse {
	values := make([]ruleResponse, len(rules))
	for index, rule := range rules {
		values[index] = mapRule(rule)
	}
	return values
}

func usedClaims(operations []rewrite.RewriteOperation) []string {
	values := make(map[string]struct{})
	for _, operation := range operations {
		for _, key := range templateReference.FindAllString(string(operation.Value), -1) {
			values[key] = struct{}{}
		}
	}
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	if len(keys) > maxUsedClaims {
		return keys[:maxUsedClaims]
	}
	return keys
}
