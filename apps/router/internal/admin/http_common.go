package admin

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"mcp-router/apps/router/internal/rewrite"
	"mcp-router/apps/router/internal/routing"
)

func decodeJSON(request *http.Request, target any) error {
	decoder := json.NewDecoder(io.LimitReader(request.Body, 2<<20))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		return ErrInvalidRequest
	}
	if decoder.Decode(&struct{}{}) != io.EOF {
		return ErrInvalidRequest
	}
	return nil
}

func writeRepositoryProblem(writer http.ResponseWriter, request *http.Request, err error) {
	switch {
	case errors.Is(err, ErrConflict):
		writeProblem(writer, request, http.StatusConflict, "conflict")
	case errors.Is(err, ErrRuleNotFound), errors.Is(err, routing.ErrRouteNotFound):
		writeProblem(writer, request, http.StatusNotFound, "not_found")
	case errors.Is(err, ErrInvalidRule), errors.Is(err, ErrInvalidPage), errors.Is(err, ErrInvalidRequest):
		writeProblem(writer, request, http.StatusBadRequest, "invalid_request")
	case errors.Is(err, rewrite.ErrInvalidTemplate), errors.Is(err, rewrite.ErrInvalidRule), errors.Is(err, rewrite.ErrInvalidPath),
		errors.Is(err, rewrite.ErrForbiddenPath), errors.Is(err, rewrite.ErrInvalidArrayIndex), errors.Is(err, rewrite.ErrMutationConflict):
		writeProblem(writer, request, http.StatusUnprocessableEntity, "invalid_rewrite_input")
	default:
		writeProblem(writer, request, http.StatusInternalServerError, "internal_error")
	}
}

func (handler *HTTPHandler) logout(writer http.ResponseWriter, request *http.Request) {
	authentication, ok := handler.readStateChange(writer, request)
	if !ok {
		return
	}
	cookie, err := handler.dependencies.Sessions.Logout(request.Context(), request)
	if err != nil {
		writeSessionProblem(writer, request, err)
		return
	}
	http.SetCookie(writer, cookie)
	if err := handler.appendAudit(request.Context(), toAdminIdentity(authentication), "admin.logout", "admin_session", "", requestID(request), nil, nil); err != nil {
		writeProblem(writer, request, http.StatusInternalServerError, "internal_error")
		return
	}
	writer.WriteHeader(http.StatusNoContent)
}
