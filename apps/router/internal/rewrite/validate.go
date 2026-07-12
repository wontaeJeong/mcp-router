package rewrite

import (
	"bytes"
	"encoding/json"
	"io"
	"strings"
)

func ValidateRule(rule RewriteRule) error {
	if len(rule.Operations) == 0 {
		return ErrInvalidRule
	}
	for _, operation := range rule.Operations {
		if err := ValidateOperation(operation); err != nil {
			return err
		}
	}
	return nil
}

func ValidateOperation(operation RewriteOperation) error {
	if operation.Op != OperationSet && operation.Op != OperationDelete && operation.Op != OperationReplaceBody {
		return ErrInvalidRule
	}
	if operation.Op == OperationReplaceBody {
		if operation.Path != "" || len(operation.Value) == 0 {
			return ErrInvalidRule
		}
		value, err := decodeJSON(operation.Value)
		if err != nil {
			return ErrInvalidTemplate
		}
		return validateTemplates(value)
	}
	path, err := parsePath(operation.Path)
	if err != nil {
		return err
	}
	if len(path) == 0 {
		return ErrInvalidPath
	}
	if operation.Op == OperationDelete {
		if len(operation.Value) != 0 {
			return ErrInvalidRule
		}
		return nil
	}
	if len(operation.Value) == 0 {
		return ErrInvalidRule
	}
	value, err := decodeJSON(operation.Value)
	if err != nil {
		return ErrInvalidTemplate
	}
	return validateTemplates(value)
}

func parsePath(path string) ([]string, error) {
	if path == "" {
		return nil, nil
	}
	if !strings.HasPrefix(path, "/") {
		return nil, ErrInvalidPath
	}
	parts := strings.Split(path[1:], "/")
	for index := range parts {
		decoded, err := decodeToken(parts[index])
		if err != nil {
			return nil, ErrInvalidPath
		}
		parts[index] = decoded
	}
	return parts, nil
}

func decodeToken(token string) (string, error) {
	var builder strings.Builder
	for index := 0; index < len(token); index++ {
		if token[index] != '~' {
			builder.WriteByte(token[index])
			continue
		}
		if index+1 >= len(token) {
			return "", ErrInvalidPath
		}
		index++
		switch token[index] {
		case '0':
			builder.WriteByte('~')
		case '1':
			builder.WriteByte('/')
		default:
			return "", ErrInvalidPath
		}
	}
	return builder.String(), nil
}

func decodeJSON(body []byte) (any, error) {
	decoder := json.NewDecoder(bytes.NewReader(body))
	decoder.UseNumber()
	var value any
	if err := decoder.Decode(&value); err != nil {
		return nil, ErrMalformedJSON
	}
	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		return nil, errExtraJSONValue
	}
	return value, nil
}
