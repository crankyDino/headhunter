// Package auth provides the concrete domain.TokenVerifier implementation.
// interfaces/http depends only on domain.TokenVerifier (see
// internal/domain/auth.go, ADR-0002's swappable-adapter pattern); this
// package is wired in once, at the composition root (cmd/server).
package auth

import (
	"context"
	"fmt"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

// HS256Verifier verifies Supabase's legacy shared-secret JWTs (HS256,
// signed with the project's JWT secret). If/when the project migrates to
// Supabase's newer JWKS-based signing keys, a second implementation can be
// added and swapped in at the composition root without touching anything
// that depends on domain.TokenVerifier.
type HS256Verifier struct {
	secret []byte
}

// NewHS256Verifier returns a verifier using the given shared secret
// (SUPABASE_JWT_SECRET).
func NewHS256Verifier(secret string) *HS256Verifier {
	return &HS256Verifier{secret: []byte(secret)}
}

func (v *HS256Verifier) VerifyUserID(_ context.Context, tokenString string) (uuid.UUID, error) {
	token, err := jwt.Parse(tokenString, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("auth: unexpected signing method %v", t.Header["alg"])
		}
		return v.secret, nil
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
