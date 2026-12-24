package auth

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"math/big"
	"net/http"
	"sync"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

// JWKSVerifier verifies Supabase's current default JWT signing scheme:
// asymmetric keys (ES256 on this project) published at the project's
// JWKS endpoint, rather than the legacy HS256 shared-secret scheme
// HS256Verifier implements. Supabase projects created or migrated to
// the newer key rotation model sign with ES256 by default — a token
// from this project's real Auth flow is rejected by HS256Verifier
// with no legacy fallback, which is why this exists alongside it.
//
// Keys are fetched once and cached for jwksCacheTTL; Supabase rotates
// keys rarely and publishes the new one before retiring the old, so a
// short cache is a reasonable tradeoff against hitting the JWKS
// endpoint on every request.
type JWKSVerifier struct {
	jwksURL string
	client  *http.Client

	mu        sync.Mutex
	keys      map[string]*ecdsa.PublicKey
	fetchedAt time.Time
}

const jwksCacheTTL = 10 * time.Minute

type jwk struct {
	Kty string `json:"kty"`
	Crv string `json:"crv"`
	Kid string `json:"kid"`
	X   string `json:"x"`
	Y   string `json:"y"`
	Alg string `json:"alg"`
}

type jwks struct {
	Keys []jwk `json:"keys"`
}

// NewJWKSVerifier returns a verifier that fetches keys from
// <supabaseURL>/auth/v1/.well-known/jwks.json.
func NewJWKSVerifier(supabaseURL string) *JWKSVerifier {
	return &JWKSVerifier{
		jwksURL: supabaseURL + "/auth/v1/.well-known/jwks.json",
		client:  &http.Client{Timeout: 10 * time.Second},
	}
}

func (v *JWKSVerifier) VerifyUserID(ctx context.Context, tokenString string) (uuid.UUID, error) {
	token, err := jwt.Parse(tokenString, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodECDSA); !ok {
			return nil, fmt.Errorf("auth: unexpected signing method %v", t.Header["alg"])
		}
		kid, _ := t.Header["kid"].(string)
		if kid == "" {
			return nil, fmt.Errorf("auth: token has no kid header")
		}
		key, err := v.keyFor(ctx, kid)
		if err != nil {
			return nil, err
		}
		return key, nil
	})
	if err != nil {
		return uuid.Nil, fmt.Errorf("auth: %w", err)
	}
	if !token.Valid {
		return uuid.Nil, fmt.Errorf("auth: invalid token")
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return uuid.Nil, fmt.Errorf("auth: unexpected claims type")
	}
	sub, ok := claims["sub"].(string)
	if !ok || sub == "" {
		return uuid.Nil, fmt.Errorf("auth: missing sub claim")
	}
	userID, err := uuid.Parse(sub)
	if err != nil {
		return uuid.Nil, fmt.Errorf("auth: sub claim is not a valid uuid: %w", err)
	}
	return userID, nil
}

func (v *JWKSVerifier) keyFor(ctx context.Context, kid string) (*ecdsa.PublicKey, error) {
	v.mu.Lock()
	defer v.mu.Unlock()

	if v.keys == nil || time.Since(v.fetchedAt) > jwksCacheTTL {
		keys, err := v.fetchKeys(ctx)
		if err != nil {
			if v.keys != nil {
				// Serve stale keys rather than fail outright if the
				// JWKS endpoint is briefly unreachable.
				if key, ok := v.keys[kid]; ok {
					return key, nil
				}
			}
			return nil, err
		}
		v.keys = keys
		v.fetchedAt = time.Now()
	}

	key, ok := v.keys[kid]
	if !ok {
		return nil, fmt.Errorf("auth: no jwks key found for kid %q", kid)
	}
	return key, nil
}

func (v *JWKSVerifier) fetchKeys(ctx context.Context) (map[string]*ecdsa.PublicKey, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, v.jwksURL, nil)
	if err != nil {
		return nil, fmt.Errorf("auth: build jwks request: %w", err)
	}
	res, err := v.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("auth: fetch jwks: %w", err)
	}
	defer func() { _ = res.Body.Close() }()

	var parsed jwks
	if err := json.NewDecoder(res.Body).Decode(&parsed); err != nil {
		return nil, fmt.Errorf("auth: decode jwks: %w", err)
	}

	keys := make(map[string]*ecdsa.PublicKey, len(parsed.Keys))
	for _, k := range parsed.Keys {
		if k.Kty != "EC" || k.Crv != "P-256" {
			continue // only ES256/P-256 supported for now
		}
		pub, err := ecPublicKeyFromJWK(k)
		if err != nil {
			continue
		}
		keys[k.Kid] = pub
	}
	if len(keys) == 0 {
		return nil, fmt.Errorf("auth: no usable EC P-256 keys in jwks response")
	}
	return keys, nil
}

func ecPublicKeyFromJWK(k jwk) (*ecdsa.PublicKey, error) {
	xBytes, err := base64.RawURLEncoding.DecodeString(k.X)
	if err != nil {
		return nil, fmt.Errorf("auth: decode jwk x: %w", err)
	}
	yBytes, err := base64.RawURLEncoding.DecodeString(k.Y)
	if err != nil {
		return nil, fmt.Errorf("auth: decode jwk y: %w", err)
	}
	return &ecdsa.PublicKey{
		Curve: elliptic.P256(),
		X:     new(big.Int).SetBytes(xBytes),
		Y:     new(big.Int).SetBytes(yBytes),
	}, nil
}
