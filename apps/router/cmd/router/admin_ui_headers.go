package main

import (
	"net/http"
	"strings"
)

func sanitizeAdminUIHeaders(headers http.Header) {
	headers.Del("Authorization")
	headers.Del("Cookie")
	for name := range headers {
		if strings.HasPrefix(strings.ToLower(name), "x-mcp-router-") {
			headers.Del(name)
		}
	}
}
