package authn

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"math"
	"strings"
	"time"
)

const maxTokenBytes = 64 << 10

type jwtHeader struct {
	Algorithm string `json:"alg"`
	KeyID     string `json:"kid"`
}

type parsedJWT struct {
	header       jwtHeader
	payload      []byte
	signingInput string
	signature    []byte
}

type oidcClaims struct {
	issuer          string
	subject         string
	audiences       []string
	authorizedParty string
	loginID         string
	groups          []string
	roles           []string
	username        string
	email           string
	expiresAt       time.Time
	notBefore       time.Time
	issuedAt        time.Time
	raw             map[string]any
}

func parseJWT(rawToken string) (parsedJWT, error) {
	if len(rawToken) == 0 || len(rawToken) > maxTokenBytes {
		return parsedJWT{}, errors.New("invalid token length")
	}
	parts := strings.Split(rawToken, ".")
	if len(parts) != 3 {
		return parsedJWT{}, errors.New("invalid JWT structure")
	}
	headerBytes, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return parsedJWT{}, err
	}
	var header jwtHeader
	if err := json.Unmarshal(headerBytes, &header); err != nil || header.Algorithm == "" || header.KeyID == "" {
		return parsedJWT{}, errors.New("invalid JWT header")
	}
	payload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return parsedJWT{}, err
	}
	signature, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil {
		return parsedJWT{}, err
	}
	return parsedJWT{header: header, payload: payload, signingInput: parts[0] + "." + parts[1], signature: signature}, nil
}

func parseClaims(payload []byte, config Config) (oidcClaims, error) {
	decoder := json.NewDecoder(bytes.NewReader(payload))
	decoder.UseNumber()
	claims := map[string]any{}
	if err := decoder.Decode(&claims); err != nil {
		return oidcClaims{}, err
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return oidcClaims{}, errors.New("invalid trailing claims")
	}
	issuer, issuerOK := claims["iss"].(string)
	subject, subjectOK := claims["sub"].(string)
	loginValue, loginValueOK := claimValue(claims, config.LoginIDClaim)
	loginID, loginIDOK := loginValue.(string)
	audiences, err := parseAudiences(claims["aud"])
	if err != nil || !issuerOK || !subjectOK || !loginValueOK || !loginIDOK {
		return oidcClaims{}, errors.New("missing required claims")
	}
	expiresAt, err := parseNumericDate(claims["exp"])
	if err != nil {
		return oidcClaims{}, err
	}
	issuedAt, err := parseNumericDate(claims["iat"])
	if err != nil {
		return oidcClaims{}, err
	}
	notBefore := time.Time{}
	if value, exists := claims["nbf"]; exists {
		notBefore, err = parseNumericDate(value)
		if err != nil {
			return oidcClaims{}, err
		}
	}
	authorizedParty, err := optionalString(claims["azp"])
	if err != nil {
		return oidcClaims{}, err
	}
	groups, err := parseGroups(claimAt(claims, config.GroupsClaim))
	if err != nil {
		return oidcClaims{}, err
	}
	rolesPath := config.RolesClaim
	if rolesPath == "" {
		rolesPath = "roles"
	}
	roles, err := parseGroups(claimAt(claims, rolesPath))
	if err != nil {
		return oidcClaims{}, err
	}
	username, err := optionalString(claimAt(claims, "preferred_username"))
	if err != nil {
		return oidcClaims{}, err
	}
	email, err := optionalString(claimAt(claims, "email"))
	if err != nil {
		return oidcClaims{}, err
	}
	return oidcClaims{issuer: issuer, subject: subject, audiences: audiences, authorizedParty: authorizedParty, loginID: loginID, groups: groups, roles: roles, username: username, email: email, expiresAt: expiresAt, notBefore: notBefore, issuedAt: issuedAt, raw: claims}, nil
}

func claimAt(claims map[string]any, path string) any {
	value, _ := claimValue(claims, path)
	return value
}

func parseAudiences(value any) ([]string, error) {
	switch audiences := value.(type) {
	case string:
		if audiences == "" {
			return nil, errors.New("empty audience")
		}
		return []string{audiences}, nil
	case []any:
		if len(audiences) == 0 {
			return nil, errors.New("empty audience")
		}
		parsed := make([]string, len(audiences))
		for index, audience := range audiences {
			value, ok := audience.(string)
			if !ok || value == "" {
				return nil, errors.New("invalid audience")
			}
			parsed[index] = value
		}
		return parsed, nil
	default:
		return nil, errors.New("missing audience")
	}
}

func parseGroups(value any) ([]string, error) {
	if value == nil {
		return nil, nil
	}
	groups, ok := value.([]any)
	if !ok {
		return nil, errors.New("invalid groups")
	}
	parsed := make([]string, len(groups))
	for index, group := range groups {
		value, ok := group.(string)
		if !ok {
			return nil, errors.New("invalid group")
		}
		parsed[index] = value
	}
	return parsed, nil
}

func optionalString(value any) (string, error) {
	if value == nil {
		return "", nil
	}
	stringValue, ok := value.(string)
	if !ok {
		return "", errors.New("invalid string claim")
	}
	return stringValue, nil
}

func parseNumericDate(value any) (time.Time, error) {
	number, ok := value.(json.Number)
	if !ok {
		return time.Time{}, errors.New("invalid numeric date")
	}
	seconds, err := number.Float64()
	if err != nil || math.IsInf(seconds, 0) || math.IsNaN(seconds) || seconds > math.MaxInt64 || seconds < math.MinInt64 {
		return time.Time{}, errors.New("invalid numeric date")
	}
	whole, fraction := math.Modf(seconds)
	return time.Unix(int64(whole), int64(fraction*1e9)).UTC(), nil
}
