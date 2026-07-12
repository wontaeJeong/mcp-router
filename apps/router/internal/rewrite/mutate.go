package rewrite

import (
	"strconv"
)

func setValue(root any, path []string, value any) (any, error) {
	current := root
	for index, token := range path {
		last := index == len(path)-1
		switch container := current.(type) {
		case map[string]any:
			if last {
				container[token] = value
				return root, nil
			}
			next, ok := container[token]
			if !ok {
				next = map[string]any{}
				container[token] = next
			}
			current = next
		case []any:
			arrayIndex, err := arrayIndex(token, len(container))
			if err != nil {
				return nil, err
			}
			if last {
				container[arrayIndex] = value
				return root, nil
			}
			current = container[arrayIndex]
		default:
			return nil, ErrMutationConflict
		}
	}
	return nil, ErrMutationConflict
}

func deleteValue(current any, path []string) (any, error) {
	token := path[0]
	last := len(path) == 1
	switch container := current.(type) {
	case map[string]any:
		child, ok := container[token]
		if !ok {
			return current, nil
		}
		if last {
			delete(container, token)
			return current, nil
		}
		updated, err := deleteValue(child, path[1:])
		if err != nil {
			return nil, err
		}
		container[token] = updated
		return current, nil
	case []any:
		arrayIndex, err := arrayIndex(token, len(container))
		if err != nil {
			return nil, err
		}
		if last {
			return append(container[:arrayIndex], container[arrayIndex+1:]...), nil
		}
		updated, err := deleteValue(container[arrayIndex], path[1:])
		if err != nil {
			return nil, err
		}
		container[arrayIndex] = updated
		return current, nil
	default:
		return nil, ErrMutationConflict
	}
}

func arrayIndex(token string, length int) (int, error) {
	if token == "-" || token == "" || (len(token) > 1 && token[0] == '0') {
		return 0, ErrInvalidArrayIndex
	}
	for _, character := range token {
		if character < '0' || character > '9' {
			return 0, ErrInvalidArrayIndex
		}
	}
	index, err := strconv.Atoi(token)
	if err != nil || index >= length {
		return 0, ErrInvalidArrayIndex
	}
	return index, nil
}
