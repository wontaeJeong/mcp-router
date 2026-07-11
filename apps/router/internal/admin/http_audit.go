package admin

import (
	"encoding/base64"
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"mcp-router/apps/router/internal/audit"
)

func (handler *HTTPHandler) listAudit(writer http.ResponseWriter, request *http.Request) {
	if _, err := handler.dependencies.Sessions.Authenticate(request.Context(), request); err != nil {
		writeSessionProblem(writer, request, err)
		return
	}
	query, err := auditQuery(request)
	if err != nil {
		writeProblem(writer, request, http.StatusBadRequest, "invalid_request")
		return
	}
	page, err := handler.dependencies.Audit.List(request.Context(), query)
	if err != nil {
		writeRepositoryProblem(writer, request, err)
		return
	}
	items := make([]auditResponse, len(page.Items))
	for index, event := range page.Items {
		items[index] = mapAudit(event)
	}
	writeJSON(writer, http.StatusOK, auditPageResponse{Items: items, NextCursor: encodeAuditCursor(page.NextCursor)})
}

func auditQuery(request *http.Request) (audit.ListQuery, error) {
	limit := 50
	if raw := request.URL.Query().Get("limit"); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil {
			return audit.ListQuery{}, err
		}
		limit = parsed
	}
	var before *audit.Cursor
	if raw := request.URL.Query().Get("cursor"); raw != "" {
		parsed, err := decodeAuditCursor(raw)
		if err != nil {
			return audit.ListQuery{}, err
		}
		before = parsed
	}
	if limit < 1 || limit > 200 {
		return audit.ListQuery{}, ErrInvalidRequest
	}
	return audit.ListQuery{Action: request.URL.Query().Get("action"), Before: before, Limit: limit}, nil
}

type auditCursorWire struct {
	CreatedAt time.Time `json:"createdAt"`
	ID        string    `json:"id"`
}

func encodeAuditCursor(cursor *audit.Cursor) *string {
	if cursor == nil {
		return nil
	}
	encoded, err := json.Marshal(auditCursorWire{CreatedAt: cursor.CreatedAt, ID: cursor.ID})
	if err != nil {
		return nil
	}
	value := base64.RawURLEncoding.EncodeToString(encoded)
	return &value
}
func decodeAuditCursor(value string) (*audit.Cursor, error) {
	encoded, err := base64.RawURLEncoding.DecodeString(value)
	if err != nil {
		return nil, err
	}
	var cursor auditCursorWire
	if err := json.Unmarshal(encoded, &cursor); err != nil || !validUUID(cursor.ID) || cursor.CreatedAt.IsZero() {
		return nil, ErrInvalidRequest
	}
	return &audit.Cursor{CreatedAt: cursor.CreatedAt, ID: cursor.ID}, nil
}

type auditResponse struct {
	ID           string          `json:"id"`
	ActorSubject string          `json:"actorSubject"`
	ActorLoginID string          `json:"actorLoginId"`
	Action       string          `json:"action"`
	ResourceType string          `json:"resourceType"`
	ResourceID   *string         `json:"resourceId"`
	RequestID    string          `json:"requestId"`
	BeforeData   json.RawMessage `json:"beforeData"`
	AfterData    json.RawMessage `json:"afterData"`
	CreatedAt    time.Time       `json:"createdAt"`
}
type auditPageResponse struct {
	Items      []auditResponse `json:"items"`
	NextCursor *string         `json:"nextCursor"`
}

func mapAudit(event audit.Event) auditResponse {
	return auditResponse{ID: event.ID, ActorSubject: event.ActorSubject, ActorLoginID: event.ActorLoginID, Action: event.Action, ResourceType: event.ResourceType, ResourceID: emptyString(event.ResourceID), RequestID: event.RequestID, BeforeData: event.BeforeData, AfterData: event.AfterData, CreatedAt: event.CreatedAt}
}
