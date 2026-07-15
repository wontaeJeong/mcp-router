package admin

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"mcp-router/apps/router/internal/routing"
)

func routeListQuery(request *http.Request) (RouteListQuery, error) {
	limit := 50
	if raw := request.URL.Query().Get("limit"); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil {
			return RouteListQuery{}, err
		}
		limit = parsed
	}
	query := RouteListQuery{AfterID: request.URL.Query().Get("cursor"), Limit: limit}
	if raw := request.URL.Query().Get("enabled"); raw != "" {
		parsed, err := strconv.ParseBool(raw)
		if err != nil {
			return RouteListQuery{}, err
		}
		query.Enabled = &parsed
	}
	if !query.Valid() || (query.AfterID != "" && !validUUID(query.AfterID)) {
		return RouteListQuery{}, ErrInvalidRequest
	}
	return query, nil
}

type routeWriteRequest struct {
	MCPName              string                   `json:"mcpName"`
	DisplayName          string                   `json:"displayName"`
	Description          string                   `json:"description"`
	UpstreamURL          string                   `json:"upstreamUrl"`
	UpstreamAuthMode     routing.UpstreamAuthMode `json:"upstreamAuthMode"`
	UpstreamSecret       *UpstreamSecret          `json:"upstreamSecret"`
	RemoveUpstreamSecret bool                     `json:"removeUpstreamSecret"`
	Enabled              bool                     `json:"enabled"`
	RequestTimeoutMS     int64                    `json:"requestTimeoutMs"`
	Version              int64                    `json:"version"`
}

func decodeRouteWrite(request *http.Request) (RouteWrite, error) {
	var body routeWriteRequest
	if err := decodeJSON(request, &body); err != nil {
		return RouteWrite{}, err
	}
	return RouteWrite{Slug: body.MCPName, DisplayName: body.DisplayName, Description: body.Description,
		UpstreamURL: body.UpstreamURL, UpstreamAuthMode: body.UpstreamAuthMode, UpstreamSecret: body.UpstreamSecret,
		RemoveUpstreamSecret: body.RemoveUpstreamSecret, Enabled: body.Enabled,
		RequestTimeout: time.Duration(body.RequestTimeoutMS) * time.Millisecond, Version: body.Version}, nil
}

type routeResponse struct {
	ID               string                   `json:"id"`
	MCPName          string                   `json:"mcpName"`
	DisplayName      string                   `json:"displayName"`
	Description      string                   `json:"description"`
	UpstreamURL      string                   `json:"upstreamUrl"`
	UpstreamAuthMode routing.UpstreamAuthMode `json:"upstreamAuthMode"`
	SecretConfigured bool                     `json:"secretConfigured"`
	Enabled          bool                     `json:"enabled"`
	RequestTimeoutMS int64                    `json:"requestTimeoutMs"`
	Version          int64                    `json:"version"`
	CreatedAt        time.Time                `json:"createdAt"`
	UpdatedAt        time.Time                `json:"updatedAt"`
}

type routePageResponse struct {
	Items      []routeResponse `json:"items"`
	NextCursor *string         `json:"nextCursor"`
}

type connectionResponse struct {
	PolicyAllowed bool    `json:"policyAllowed"`
	TCPConnected  bool    `json:"tcpConnected"`
	TLSConnected  bool    `json:"tlsConnected"`
	HTTPResponded bool    `json:"httpResponded"`
	LatencyMS     int64   `json:"latencyMs"`
	StatusCode    *int    `json:"statusCode"`
	ContentType   *string `json:"contentType"`
	ErrorCode     *string `json:"errorCode"`
}

func mapRoute(route Route) routeResponse {
	return routeResponse{ID: route.ID, MCPName: route.Slug, DisplayName: route.DisplayName, Description: route.Description,
		UpstreamURL: route.UpstreamURL, UpstreamAuthMode: route.UpstreamAuthMode, SecretConfigured: route.SecretConfigured,
		Enabled: route.Enabled, RequestTimeoutMS: route.RequestTimeout.Milliseconds(), Version: route.Version,
		CreatedAt: route.CreatedAt, UpdatedAt: route.UpdatedAt}
}

func mapRoutes(routes []Route) []routeResponse {
	values := make([]routeResponse, len(routes))
	for index, route := range routes {
		values[index] = mapRoute(route)
	}
	return values
}

func positiveInt64(value string) (int64, error) {
	parsed, err := strconv.ParseInt(value, 10, 64)
	if err != nil || parsed < 1 {
		return 0, ErrInvalidRequest
	}
	return parsed, nil
}

func emptyString(value string) *string {
	if value == "" {
		return nil
	}
	return &value
}

func auditJSON(value any) json.RawMessage {
	encoded, err := json.Marshal(value)
	if err != nil {
		return nil
	}
	return encoded
}
