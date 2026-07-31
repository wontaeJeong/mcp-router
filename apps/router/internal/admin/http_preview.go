package admin

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"

	"mcp-router/apps/router/internal/identity"
	"mcp-router/apps/router/internal/rewrite"
)

func (handler *HTTPHandler) preview(writer http.ResponseWriter, request *http.Request) {
	authentication, ok := handler.readStateChange(writer, request)
	if !ok {
		return
	}
	routeID := chi.URLParam(request, "id")
	preview, err := decodePreview(request)
	if !validUUID(routeID) || err != nil {
		writeProblem(writer, request, http.StatusBadRequest, "invalid_request")
		return
	}
	result, err := handler.dependencies.Preview.Preview(request.Context(), PreviewRequest{RouteID: routeID, Identity: handler.dependencies.RewriteContext.Project(preview.IdentityValue()), Body: preview.Body})
	if err != nil {
		writeRepositoryProblem(writer, request, err)
		return
	}
	response := previewResponse{MatchedRules: result.MatchedRules, Before: result.Before, After: result.After,
		Operations: mapOperations(result.Operations), UsedClaims: result.UsedClaims, Warnings: result.Warnings, Errors: result.Errors}
	if err := handler.appendAudit(request.Context(), toAdminIdentity(authentication), "rewrite.preview", "route", routeID, requestID(request), nil, nil); err != nil {
		writeProblem(writer, request, http.StatusInternalServerError, "internal_error")
		return
	}
	writeJSON(writer, http.StatusOK, response)
}

type previewRequest struct {
	Identity previewIdentity `json:"identity"`
	Body     json.RawMessage `json:"body"`
}
type previewIdentity struct {
	Subject  string         `json:"sub"`
	LoginID  string         `json:"loginid"`
	Issuer   string         `json:"issuer"`
	Audience any            `json:"audience"`
	Username string         `json:"username"`
	Email    string         `json:"email"`
	Groups   []string       `json:"groups"`
	Roles    []string       `json:"roles"`
	Claims   map[string]any `json:"claims"`
}

func decodePreview(request *http.Request) (previewRequest, error) {
	var body previewRequest
	if err := decodeJSON(request, &body); err != nil || body.Identity.Subject == "" || body.Identity.LoginID == "" || body.Identity.Issuer == "" || !json.Valid(body.Body) {
		return previewRequest{}, ErrInvalidRequest
	}
	var object map[string]json.RawMessage
	if json.Unmarshal(body.Body, &object) != nil {
		return previewRequest{}, ErrInvalidRequest
	}
	return body, nil
}
func (request previewRequest) IdentityValue() identity.Identity {
	return identity.Identity{Subject: request.Identity.Subject, LoginID: request.Identity.LoginID, Issuer: request.Identity.Issuer, Audience: request.Identity.Audience, Username: request.Identity.Username, Email: request.Identity.Email, Groups: request.Identity.Groups, Roles: request.Identity.Roles, Claims: request.Identity.Claims}
}

type previewResponse struct {
	MatchedRules []string            `json:"matchedRules"`
	Before       json.RawMessage     `json:"before"`
	After        json.RawMessage     `json:"after"`
	Operations   []operationResponse `json:"operations"`
	UsedClaims   []string            `json:"usedClaims"`
	Warnings     []string            `json:"warnings"`
	Errors       []string            `json:"errors"`
}

func mapOperations(operations []rewrite.RewriteOperation) []operationResponse {
	values := make([]operationResponse, len(operations))
	for index, operation := range operations {
		values[index] = operationResponse{Op: operation.Op, Path: operation.Path, Value: operation.Value}
	}
	return values
}
