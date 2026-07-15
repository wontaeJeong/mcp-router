package audit

import (
	"encoding/json"
	"errors"
)

var ErrInvalidDocument = errors.New("audit: document must be an object")

var auditableFields = map[string]struct{}{
	"description": {}, "displayName": {}, "enabled": {}, "id": {}, "matchMethod": {},
	"matchName": {}, "mcpId": {}, "mcpName": {}, "name": {}, "priority": {},
	"requestTimeoutMs": {}, "routeId": {}, "slug": {}, "upstreamAuthMode": {},
	"upstreamUrl": {}, "version": {},
}

func RedactDocument(document json.RawMessage) (json.RawMessage, error) {
	if len(document) == 0 || string(document) == "null" {
		return nil, nil
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(document, &fields); err != nil {
		return nil, ErrInvalidDocument
	}
	redacted := make(map[string]json.RawMessage, len(fields))
	for field, value := range fields {
		if _, allowed := auditableFields[field]; !allowed || !isScalar(value) {
			continue
		}
		redacted[field] = value
	}
	encoded, err := json.Marshal(redacted)
	if err != nil {
		return nil, errors.New("audit: encode redacted document")
	}
	return encoded, nil
}

func isScalar(value json.RawMessage) bool {
	if len(value) == 0 {
		return false
	}
	return value[0] != '{' && value[0] != '['
}
