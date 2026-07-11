package identity

// Identity is the trusted principal produced by a TokenValidator.
// Claims may contain heterogeneous OIDC values and must never be logged wholesale.
type Identity struct {
	Subject string
	LoginID string
	Issuer  string
	Groups  []string
	Claims  map[string]any
}
