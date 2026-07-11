package admin

import "testing"

func TestOIDCConfig_Valid_allows_paired_local_HTTP_but_rejects_mixed_production_scheme(t *testing.T) {
	base := OIDCConfig{ClientID: "client", ClientSecret: "secret", AllowedGroups: []string{"admins"}, GroupsClaim: "groups", LoginIDClaim: "loginid"}
	local := base
	local.Issuer = "http://localhost:8180/realms/local"
	local.RedirectURL = "http://localhost:8080/admin/oidc/callback"
	mixedIssuer := base
	mixedIssuer.Issuer = local.Issuer
	mixedIssuer.RedirectURL = "https://router.example/admin/oidc/callback"
	mixedCallback := base
	mixedCallback.Issuer = "https://issuer.example"
	mixedCallback.RedirectURL = "http://router.example/admin/oidc/callback"

	if !local.Valid() {
		t.Fatal("paired local HTTP OIDC configuration was rejected")
	}
	if mixedIssuer.Valid() {
		t.Fatal("HTTP issuer with HTTPS callback was accepted")
	}
	if mixedCallback.Valid() {
		t.Fatal("HTTPS issuer with HTTP callback was accepted")
	}
}
