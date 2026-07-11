package proxy

import (
	"encoding/json"
	"net/http"
	"strings"

	"mcp-router/apps/router/internal/routing"
)

const maxTrustedHeaderBytes = 4096

var hopByHopHeaders = map[string]struct{}{
	"connection": {}, "keep-alive": {}, "proxy-authenticate": {}, "proxy-authorization": {},
	"te": {}, "trailer": {}, "transfer-encoding": {}, "upgrade": {},
}

func scrubInboundCredentials(headers http.Header) {
	for name := range headers {
		if strings.EqualFold(name, "Authorization") || strings.HasPrefix(strings.ToLower(name), "x-mcp-router-") {
			headers.Del(name)
		}
	}
}

func isHopByHopHeader(name string) bool {
	_, forbidden := hopByHopHeaders[strings.ToLower(name)]
	return forbidden
}

func injectTrustedHeaders(headers http.Header, request Request) {
	headers.Set("X-MCP-Router-Subject", safeHeaderValue(request.Identity.Subject))
	headers.Set("X-MCP-Router-LoginID", safeHeaderValue(request.Identity.LoginID))
	headers.Set("X-MCP-Router-Issuer", safeHeaderValue(request.Identity.Issuer))
	headers.Set("X-MCP-Router-Request-ID", safeHeaderValue(request.RequestID))
	headers.Set("X-MCP-Router-Groups", safeGroups(request.Identity.Groups))
}

func safeHeaderValue(value string) string {
	if len(value) > maxTrustedHeaderBytes || strings.ContainsAny(value, "\r\n\x00") {
		return ""
	}
	return value
}

func safeGroups(groups []string) string {
	safe := make([]string, 0, len(groups))
	for _, group := range groups {
		if safeHeaderValue(group) != "" {
			safe = append(safe, group)
		}
	}
	encoded, err := json.Marshal(safe)
	if err != nil || len(encoded) > maxTrustedHeaderBytes {
		return "[]"
	}
	return string(encoded)
}

var _ routing.Forwarder = forwarder{}
