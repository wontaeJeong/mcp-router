package admin

import (
	"net/http"

	"github.com/go-chi/chi/v5"
)

func (handler *HTTPHandler) listRoutes(writer http.ResponseWriter, request *http.Request) {
	if _, err := handler.dependencies.Sessions.Authenticate(request.Context(), request); err != nil {
		writeSessionProblem(writer, request, err)
		return
	}
	query, err := routeListQuery(request)
	if err != nil {
		writeProblem(writer, request, http.StatusBadRequest, "invalid_request")
		return
	}
	page, err := handler.dependencies.Routes.List(request.Context(), query)
	if err != nil {
		writeRepositoryProblem(writer, request, err)
		return
	}
	writeJSON(writer, http.StatusOK, routePageResponse{Items: mapRoutes(page.Items), NextCursor: emptyString(page.NextCursor)})
}

func (handler *HTTPHandler) createRoute(writer http.ResponseWriter, request *http.Request) {
	authentication, ok := handler.readStateChange(writer, request)
	if !ok {
		return
	}
	write, err := decodeRouteWrite(request)
	if err != nil {
		writeProblem(writer, request, http.StatusBadRequest, "invalid_request")
		return
	}
	if validateRouteWrite(write, true) != nil {
		writeProblem(writer, request, http.StatusUnprocessableEntity, "invalid_configuration")
		return
	}
	route, err := handler.dependencies.Routes.Create(request.Context(), write)
	if err != nil {
		writeRepositoryProblem(writer, request, err)
		return
	}
	response := mapRoute(route)
	if err := handler.appendAudit(request.Context(), toAdminIdentity(authentication), "route.create", "route", route.ID, requestID(request), nil, auditJSON(response)); err != nil {
		writeProblem(writer, request, http.StatusInternalServerError, "internal_error")
		return
	}
	writeJSON(writer, http.StatusCreated, response)
}

func (handler *HTTPHandler) getRoute(writer http.ResponseWriter, request *http.Request) {
	if _, err := handler.dependencies.Sessions.Authenticate(request.Context(), request); err != nil {
		writeSessionProblem(writer, request, err)
		return
	}
	id := chi.URLParam(request, "id")
	if !validUUID(id) {
		writeProblem(writer, request, http.StatusBadRequest, "invalid_request")
		return
	}
	route, err := handler.dependencies.Routes.Get(request.Context(), id)
	if err != nil {
		writeRepositoryProblem(writer, request, err)
		return
	}
	writeJSON(writer, http.StatusOK, mapRoute(route))
}

func (handler *HTTPHandler) updateRoute(writer http.ResponseWriter, request *http.Request) {
	authentication, ok := handler.readStateChange(writer, request)
	if !ok {
		return
	}
	id := chi.URLParam(request, "id")
	write, err := decodeRouteWrite(request)
	write.ID = id
	if !validUUID(id) || err != nil {
		writeProblem(writer, request, http.StatusBadRequest, "invalid_request")
		return
	}
	if validateRouteWrite(write, false) != nil {
		writeProblem(writer, request, http.StatusUnprocessableEntity, "invalid_configuration")
		return
	}
	before, err := handler.dependencies.Routes.Get(request.Context(), id)
	if err != nil {
		writeRepositoryProblem(writer, request, err)
		return
	}
	write, err = normalizeRouteUpdate(write, before)
	if err != nil {
		writeProblem(writer, request, http.StatusBadRequest, "invalid_request")
		return
	}
	route, err := handler.dependencies.Routes.Update(request.Context(), write)
	if err != nil {
		writeRepositoryProblem(writer, request, err)
		return
	}
	response := mapRoute(route)
	if err := handler.appendAudit(request.Context(), toAdminIdentity(authentication), "route.update", "route", id, requestID(request), auditJSON(mapRoute(before)), auditJSON(response)); err != nil {
		writeProblem(writer, request, http.StatusInternalServerError, "internal_error")
		return
	}
	writeJSON(writer, http.StatusOK, response)
}

func (handler *HTTPHandler) disableRoute(writer http.ResponseWriter, request *http.Request) {
	authentication, ok := handler.readStateChange(writer, request)
	if !ok {
		return
	}
	id := chi.URLParam(request, "id")
	version, err := positiveInt64(request.URL.Query().Get("version"))
	if !validUUID(id) || err != nil {
		writeProblem(writer, request, http.StatusBadRequest, "invalid_request")
		return
	}
	before, err := handler.dependencies.Routes.Get(request.Context(), id)
	if err != nil {
		writeRepositoryProblem(writer, request, err)
		return
	}
	if err := handler.dependencies.Routes.Delete(request.Context(), id, version); err != nil {
		writeRepositoryProblem(writer, request, err)
		return
	}
	if err := handler.appendAudit(request.Context(), toAdminIdentity(authentication), "route.disable", "route", id, requestID(request), auditJSON(mapRoute(before)), nil); err != nil {
		writeProblem(writer, request, http.StatusInternalServerError, "internal_error")
		return
	}
	writer.WriteHeader(http.StatusNoContent)
}

func (handler *HTTPHandler) connectionTest(writer http.ResponseWriter, request *http.Request) {
	authentication, ok := handler.readStateChange(writer, request)
	if !ok {
		return
	}
	id := chi.URLParam(request, "id")
	if !validUUID(id) {
		writeProblem(writer, request, http.StatusBadRequest, "invalid_request")
		return
	}
	route, err := handler.dependencies.Routes.Get(request.Context(), id)
	if err != nil {
		writeRepositoryProblem(writer, request, err)
		return
	}
	result := handler.dependencies.Connection.Test(request.Context(), route.UpstreamURL)
	response := connectionResponse{PolicyAllowed: result.PolicyAllowed, TCPConnected: result.TCPConnected, TLSConnected: result.TLSConnected,
		HTTPResponded: result.HTTPResponded, LatencyMS: result.Latency.Milliseconds(), StatusCode: result.StatusCode, ContentType: emptyString(result.ContentType), ErrorCode: emptyString(result.ErrorCode)}
	if err := handler.appendAudit(request.Context(), toAdminIdentity(authentication), "route.connection_test", "route", id, requestID(request), nil, auditJSON(response)); err != nil {
		writeProblem(writer, request, http.StatusInternalServerError, "internal_error")
		return
	}
	writeJSON(writer, http.StatusOK, response)
}
