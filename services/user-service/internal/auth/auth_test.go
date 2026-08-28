package auth

import "testing"

func TestAccessTokenRoundTrip(t *testing.T) {
	manager := NewManager("test-secret")
	token, err := manager.CreateAccessToken("user-id", "user@example.com", []string{"owner"})
	if err != nil {
		t.Fatalf("CreateAccessToken() error = %v", err)
	}

	claims, err := manager.ParseAccessToken(token)
	if err != nil {
		t.Fatalf("ParseAccessToken() error = %v", err)
	}
	if claims.Subject != "user-id" || claims.Email != "user@example.com" || len(claims.Roles) != 1 || claims.Roles[0] != "owner" {
		t.Fatalf("unexpected claims: %+v", claims)
	}
}

func TestAccessTokenRejectsOtherSecret(t *testing.T) {
	token, err := NewManager("issuer-secret").CreateAccessToken("user-id", "user@example.com", []string{"customer"})
	if err != nil {
		t.Fatalf("CreateAccessToken() error = %v", err)
	}

	if _, err := NewManager("other-secret").ParseAccessToken(token); err == nil {
		t.Fatal("ParseAccessToken() error = nil, want signature validation failure")
	}
}
