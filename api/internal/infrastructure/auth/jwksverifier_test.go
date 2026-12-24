package auth_test

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"os"
	"testing"

	"github.com/crankyDino/headhunter/api/internal/infrastructure/auth"
)

// TestJWKSVerifier_RealSupabaseToken_VerifiesAndExtractsUserID is a live
// integration test: it signs in against the real Supabase project (same
// as every other live DB test in this package — ADR-0003's approach,
// nothing here is a true external edge) with a throwaway, immediately
// deleted test user, and confirms the resulting real ES256 token
// verifies against the project's real JWKS endpoint. This is the
// scenario that silently failed before JWKSVerifier existed: Supabase
// now signs with ES256/JWKS by default, not the legacy HS256 shared
// secret, and the old HS256Verifier rejected every real token.
func TestJWKSVerifier_RealSupabaseToken_VerifiesAndExtractsUserID(t *testing.T) {
	supabaseURL := os.Getenv("SUPABASE_URL")
	anonKey := os.Getenv("SUPABASE_ANON_KEY")
	serviceRoleKey := os.Getenv("SUPABASE_SERVICE_ROLE_KEY")
	if supabaseURL == "" || anonKey == "" || serviceRoleKey == "" {
		t.Skip("SUPABASE_URL/SUPABASE_ANON_KEY/SUPABASE_SERVICE_ROLE_KEY not set")
	}

	email := "jwks-verifier-test-" + randomSuffix() + "@example.invalid"
	password := "Test-" + randomSuffix() + "-Pw1!"

	userID := createSupabaseUser(t, supabaseURL, serviceRoleKey, email, password)
	t.Cleanup(func() { deleteSupabaseUser(t, supabaseURL, serviceRoleKey, userID) })

	token := signInAndGetToken(t, supabaseURL, anonKey, email, password)

	v := auth.NewJWKSVerifier(supabaseURL)
	gotUserID, err := v.VerifyUserID(context.Background(), token)
	if err != nil {
		t.Fatalf("VerifyUserID: %v", err)
	}
	if gotUserID.String() != userID {
		t.Fatalf("got user id %s, want %s", gotUserID, userID)
	}
}

func TestJWKSVerifier_MalformedToken_Rejected(t *testing.T) {
	supabaseURL := os.Getenv("SUPABASE_URL")
	if supabaseURL == "" {
		t.Skip("SUPABASE_URL not set")
	}
	v := auth.NewJWKSVerifier(supabaseURL)
	if _, err := v.VerifyUserID(context.Background(), "not-a-jwt"); err == nil {
		t.Fatal("expected an error for a malformed token, got nil")
	}
}

func randomSuffix() string {
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func jsonReader(b []byte) *bytes.Reader {
	return bytes.NewReader(b)
}

func createSupabaseUser(t *testing.T, supabaseURL, serviceRoleKey, email, password string) string {
	t.Helper()
	body, _ := json.Marshal(map[string]any{
		"email": email, "password": password, "email_confirm": true,
	})
	req, _ := http.NewRequest(http.MethodPost, supabaseURL+"/auth/v1/admin/users", jsonReader(body))
	req.Header.Set("apikey", serviceRoleKey)
	req.Header.Set("Authorization", "Bearer "+serviceRoleKey)
	req.Header.Set("Content-Type", "application/json")
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("create supabase user: %v", err)
	}
	defer func() { _ = res.Body.Close() }()
	var out struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(res.Body).Decode(&out); err != nil {
		t.Fatalf("decode create user response: %v", err)
	}
	if out.ID == "" {
		t.Fatalf("create supabase user: no id in response (status %d)", res.StatusCode)
	}
	return out.ID
}

func deleteSupabaseUser(t *testing.T, supabaseURL, serviceRoleKey, userID string) {
	t.Helper()
	req, _ := http.NewRequest(http.MethodDelete, supabaseURL+"/auth/v1/admin/users/"+userID, nil)
	req.Header.Set("apikey", serviceRoleKey)
	req.Header.Set("Authorization", "Bearer "+serviceRoleKey)
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Logf("cleanup: delete supabase user: %v", err)
		return
	}
	_ = res.Body.Close()
}

func signInAndGetToken(t *testing.T, supabaseURL, anonKey, email, password string) string {
	t.Helper()
	body, _ := json.Marshal(map[string]string{"email": email, "password": password})
	req, _ := http.NewRequest(http.MethodPost, supabaseURL+"/auth/v1/token?grant_type=password", jsonReader(body))
	req.Header.Set("apikey", anonKey)
	req.Header.Set("Content-Type", "application/json")
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("sign in: %v", err)
	}
	defer func() { _ = res.Body.Close() }()
	var out struct {
		AccessToken string `json:"access_token"`
	}
	if err := json.NewDecoder(res.Body).Decode(&out); err != nil {
		t.Fatalf("decode sign in response: %v", err)
	}
	if out.AccessToken == "" {
		t.Fatalf("sign in: no access_token in response (status %d)", res.StatusCode)
	}
	return out.AccessToken
}
