package admin

import (
	"net/http"
	"regexp"
	"slices"
	"strings"

	"mcp-router/apps/router/internal/identity"
	"mcp-router/apps/router/internal/rewrite"
)

const maxUsedClaims = 32

type RewriteContext interface {
	Schema() []RewriteContextSchemaEntry
	Project(identity.Identity) identity.Identity
	Validate(rewrite.RewriteOperation) error
}

type RewriteContextSchemaEntry struct {
	Key         string
	Label       string
	Type        string
	Description string
}

type rewriteContext struct {
	allowed  []string
	denied   []string
	allowAll bool
}

type rewriteContextSchemaResponse struct {
	Entries []rewriteContextSchemaEntry `json:"entries"`
}

type rewriteContextSchemaEntry struct {
	Key         string `json:"key"`
	Label       string `json:"label"`
	Type        string `json:"type"`
	Description string `json:"description"`
}

func NewRewriteContext(allowed []string, denied []string, allowAll bool) RewriteContext {
	return rewriteContext{allowed: slices.Clone(allowed), denied: slices.Clone(denied), allowAll: allowAll}
}

func (context rewriteContext) Schema() []RewriteContextSchemaEntry {
	entries := fixedRewriteContextEntries(context.denied)
	paths := make(map[string]struct{})
	for _, path := range context.allowed {
		if path == "" || deniedClaimPath(path, context.denied) {
			continue
		}
		paths[path] = struct{}{}
	}
	customPaths := make([]string, 0, len(paths))
	for path := range paths {
		customPaths = append(customPaths, path)
	}
	slices.Sort(customPaths)
	for _, path := range customPaths {
		entries = append(entries, RewriteContextSchemaEntry{Key: "${claims." + path + "}", Label: path, Type: "json", Description: "Allowlisted custom OIDC claim."})
	}
	return entries
}

func (context rewriteContext) Project(sample identity.Identity) identity.Identity {
	return identity.ProjectForRewrite(sample, context.allowed, context.denied, context.allowAll)
}

func (context rewriteContext) Validate(operation rewrite.RewriteOperation) error {
	if err := ValidateRewriteOperation(operation); err != nil {
		return err
	}
	allowed := make(map[string]struct{})
	for _, entry := range context.Schema() {
		allowed[entry.Key] = struct{}{}
	}
	for _, key := range templateReference.FindAllString(string(operation.Value), -1) {
		path, customClaim := strings.CutPrefix(key, "${claims.")
		if !customClaim {
			if strings.HasPrefix(key, "${identity.") {
				if _, found := allowed[key]; !found {
					return ErrInvalidRequest
				}
			}
			continue
		}
		path = strings.TrimSuffix(path, "}")
		if deniedClaimPath(path, context.denied) {
			return ErrInvalidRequest
		}
		if context.allowAll {
			continue
		}
		if _, found := allowed[key]; !found {
			return ErrInvalidRequest
		}
	}
	return nil
}

func fixedRewriteContextEntries(denied []string) []RewriteContextSchemaEntry {
	entries := []RewriteContextSchemaEntry{
		{Key: "${identity.sub}", Label: "Subject", Type: "string", Description: "Verified OIDC subject."},
		{Key: "${identity.issuer}", Label: "Issuer", Type: "string", Description: "Verified OIDC issuer."},
		{Key: "${identity.audience}", Label: "Audience", Type: "json", Description: "Verified OIDC audience."},
		{Key: "${identity.loginid}", Label: "Login ID", Type: "string", Description: "Configured verified login identifier."},
		{Key: "${identity.username}", Label: "Username", Type: "string", Description: "Verified preferred username."},
		{Key: "${identity.email}", Label: "Email", Type: "string", Description: "Verified email address."},
		{Key: "${identity.groups}", Label: "Groups", Type: "array", Description: "Verified group memberships."},
		{Key: "${identity.roles}", Label: "Roles", Type: "array", Description: "Verified role memberships."},
		{Key: "${request.id}", Label: "Request ID", Type: "json", Description: "JSON-RPC request identifier."},
		{Key: "${request.route}", Label: "Route", Type: "string", Description: "Resolved route slug."},
		{Key: "${request.request_id}", Label: "Trace ID", Type: "string", Description: "Router request identifier."},
	}
	return slices.DeleteFunc(entries, func(entry RewriteContextSchemaEntry) bool {
		return (entry.Key == "${identity.email}" && deniedClaimPath("email", denied)) ||
			(entry.Key == "${identity.groups}" && deniedClaimPath("groups", denied)) ||
			(entry.Key == "${identity.roles}" && deniedClaimPath("roles", denied))
	})
}

func deniedClaimPath(path string, denied []string) bool {
	for _, deniedPath := range denied {
		if path == deniedPath || strings.HasPrefix(path, deniedPath+".") || strings.HasPrefix(deniedPath, path+".") {
			return true
		}
	}
	return false
}

var templateReference = regexp.MustCompile(`\$\{[^{}]+\}`)

func (handler *HTTPHandler) rewriteContextSchema(writer http.ResponseWriter, request *http.Request) {
	if _, err := handler.dependencies.Sessions.Authenticate(request.Context(), request); err != nil {
		writeSessionProblem(writer, request, err)
		return
	}
	entries := handler.dependencies.RewriteContext.Schema()
	response := rewriteContextSchemaResponse{Entries: make([]rewriteContextSchemaEntry, len(entries))}
	for index, entry := range entries {
		response.Entries[index] = rewriteContextSchemaEntry{Key: entry.Key, Label: entry.Label, Type: entry.Type, Description: entry.Description}
	}
	writeJSON(writer, http.StatusOK, response)
}
