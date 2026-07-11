package authn

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

const maxOIDCResponseBytes = 1 << 20

type discoveryDocument struct {
	Issuer  string `json:"issuer"`
	JWKSURL string `json:"jwks_uri"`
}

type jwksDocument struct {
	Keys []json.RawMessage `json:"keys"`
}

func (validator *OIDCIDTokenValidator) keyFor(ctx context.Context, keyID string) (verificationKey, error) {
	for {
		now := validator.now()
		validator.mu.Lock()
		if now.Before(validator.expiresAt) {
			if key, found := validator.keys[keyID]; found {
				validator.mu.Unlock()
				return key, nil
			}
		}
		if validator.refreshing != nil {
			refreshing := validator.refreshing
			validator.mu.Unlock()
			select {
			case <-refreshing:
				continue
			case <-ctx.Done():
				return verificationKey{}, fmt.Errorf("wait for JWKS refresh: %w", ctx.Err())
			}
		}
		if now.Before(validator.nextRefresh) {
			validator.mu.Unlock()
			return verificationKey{}, errors.New("unknown key ID")
		}
		refreshing := make(chan struct{})
		validator.refreshing = refreshing
		validator.mu.Unlock()

		keys, err := validator.fetchKeys(ctx)
		validator.mu.Lock()
		if err == nil {
			validator.keys = keys
			validator.expiresAt = validator.now().Add(jwksCacheTTL)
		}
		close(refreshing)
		validator.refreshing = nil
		key, found := validator.keys[keyID]
		if err != nil || !found {
			validator.nextRefresh = validator.now().Add(jwksRefreshCooldown)
		} else {
			validator.nextRefresh = time.Time{}
		}
		validator.mu.Unlock()
		if err != nil {
			return verificationKey{}, err
		}
		if !found {
			return verificationKey{}, errors.New("unknown key ID")
		}
		return key, nil
	}
}

func (validator *OIDCIDTokenValidator) fetchKeys(ctx context.Context) (map[string]verificationKey, error) {
	discoveryURL := strings.TrimRight(validator.config.Issuer, "/") + "/.well-known/openid-configuration"
	var metadata discoveryDocument
	if err := validator.getJSON(ctx, discoveryURL, &metadata); err != nil {
		return nil, fmt.Errorf("fetch discovery: %w", err)
	}
	if metadata.Issuer != validator.config.Issuer || metadata.JWKSURL == "" {
		return nil, errors.New("invalid discovery document")
	}
	var document jwksDocument
	if err := validator.getJSON(ctx, metadata.JWKSURL, &document); err != nil {
		return nil, fmt.Errorf("fetch JWKS: %w", err)
	}
	keys, err := parseJWKS(document)
	if err != nil {
		return nil, err
	}
	return keys, nil
}

func (validator *OIDCIDTokenValidator) getJSON(ctx context.Context, address string, output any) error {
	if err := validator.validateFetchURL(ctx, address); err != nil {
		return err
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return err
	}
	response, err := validator.client.Do(request)
	if err != nil {
		return err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("unexpected status %d", response.StatusCode)
	}
	decoder := json.NewDecoder(io.LimitReader(response.Body, maxOIDCResponseBytes))
	if err := decoder.Decode(output); err != nil {
		return err
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return errors.New("invalid JSON response")
	}
	return nil
}
