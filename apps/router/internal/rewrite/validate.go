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
	if len(rule.Operations) != 1 {
		for _, operation := range rule.Operations {
			if operation.Op == OperationReplaceBody {
				return ErrInvalidRule
			}
		}
	}
	deletedPaths := make([][]string, 0, len(rule.Operations))
	for _, operation := range rule.Operations {
		if err := ValidateOperation(operation); err != nil {
			return err
		}
		if operation.Op == OperationReplaceBody {
			continue
		}
		path, err := parsePath(operation.Path)
		if err != nil {
			return err
		}
		for _, deletedPath := range deletedPaths {
			if isDescendantPath(path, deletedPath) {
				return ErrMutationConflict
			}
		}
		if operation.Op == OperationDelete {
			deletedPaths = append(deletedPaths, path)
		}
	}
	return nil
}

func isDescendantPath(path, ancestor []string) bool {
	if len(path) <= len(ancestor) {
		return false
	}
	for index := range ancestor {
		if path[index] != ancestor[index] {
			return false
		}
	}
	return true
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
