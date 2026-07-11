package rewrite

import "errors"

type ErrorCode string

const (
	CodeBodyTooLarge     ErrorCode = "body_too_large"
	CodeMalformedJSON    ErrorCode = "malformed_json"
	CodeInvalidPath      ErrorCode = "invalid_path"
	CodeForbiddenPath    ErrorCode = "forbidden_path"
	CodeInvalidRule      ErrorCode = "invalid_rule"
	CodeInvalidTemplate  ErrorCode = "invalid_template"
	CodeInvalidArray     ErrorCode = "invalid_array_index"
	CodeMutationConflict ErrorCode = "mutation_conflict"
)

type Error struct{ Code ErrorCode }

func (rewriteError *Error) Error() string { return "rewrite: " + string(rewriteError.Code) }

func (rewriteError *Error) Is(target error) bool {
	other, ok := target.(*Error)
	return ok && rewriteError.Code == other.Code
}

var (
	ErrBodyTooLarge      = &Error{Code: CodeBodyTooLarge}
	ErrMalformedJSON     = &Error{Code: CodeMalformedJSON}
	ErrInvalidPath       = &Error{Code: CodeInvalidPath}
	ErrForbiddenPath     = &Error{Code: CodeForbiddenPath}
	ErrInvalidRule       = &Error{Code: CodeInvalidRule}
	ErrInvalidTemplate   = &Error{Code: CodeInvalidTemplate}
	ErrInvalidArrayIndex = &Error{Code: CodeInvalidArray}
	ErrMutationConflict  = &Error{Code: CodeMutationConflict}
)

var errExtraJSONValue = errors.New("extra JSON value")

var ErrRepository = errors.New("rewrite repository failure")
