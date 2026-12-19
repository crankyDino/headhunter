package auth_test

import (
	"context"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"

	"github.com/crankyDino/headhunter/api/internal/infrastructure/auth"
)

const testSecret = "test-secret-not-real"

func signToken(t *testing.T, claims jwt.MapClaims, secret string) string {
	t.Helper()
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString([]byte(secret))
	if err != nil {
		t.Fatalf("sign token: %v", err)
	}
	return signed
}

func TestHS256Verifier_ValidToken_ReturnsUserID(t *testing.T) {
	userID := uuid.New()
	v := auth.NewHS256Verifier(testSecret)
	token := signToken(t, jwt.MapClaims{
		"sub":  userID.String(),
		"role": "authenticated",
		"exp":  time.Now().Add(time.Hour).Unix(),
	}, testSecret)

	got, err := v.VerifyUserID(context.Background(), token)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != userID {
		t.Fatalf("got %v, want %v", got, userID)
	}
}

func TestHS256Verifier_ExpiredToken_Rejected(t *testing.T) {
	v := auth.NewHS256Verifier(testSecret)
	token := signToken(t, jwt.MapClaims{
		"sub": uuid.New().String(),
		"exp": time.Now().Add(-time.Hour).Unix(),
	}, testSecret)

	_, err := v.VerifyUserID(context.Background(), token)
	if err == nil {
		t.Fatal("expected an error for an expired token")
	}
}

func TestHS256Verifier_WrongSecret_Rejected(t *testing.T) {
	v := auth.NewHS256Verifier(testSecret)
	token := signToken(t, jwt.MapClaims{
		"sub": uuid.New().String(),
		"exp": time.Now().Add(time.Hour).Unix(),
	}, "a-different-secret")

	_, err := v.VerifyUserID(context.Background(), token)
	if err == nil {
		t.Fatal("expected an error for a token signed with a different secret")
	}
}

func TestHS256Verifier_MissingSubClaim_Rejected(t *testing.T) {
	v := auth.NewHS256Verifier(testSecret)
	token := signToken(t, jwt.MapClaims{
		"exp": time.Now().Add(time.Hour).Unix(),
	}, testSecret)

	_, err := v.VerifyUserID(context.Background(), token)
	if err == nil {
		t.Fatal("expected an error for a token with no sub claim")
	}
}

func TestHS256Verifier_NonUUIDSubClaim_Rejected(t *testing.T) {
	v := auth.NewHS256Verifier(testSecret)
	token := signToken(t, jwt.MapClaims{
		"sub": "not-a-uuid",
		"exp": time.Now().Add(time.Hour).Unix(),
	}, testSecret)

	_, err := v.VerifyUserID(context.Background(), token)
	if err == nil {
		t.Fatal("expected an error for a non-UUID sub claim")
	}
}

func TestHS256Verifier_MalformedToken_Rejected(t *testing.T) {
	v := auth.NewHS256Verifier(testSecret)

	_, err := v.VerifyUserID(context.Background(), "not.a.token")
	if err == nil {
		t.Fatal("expected an error for a malformed token")
	}
}
