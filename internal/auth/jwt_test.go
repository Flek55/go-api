package auth

import (
	"bookings-api/internal/domain"
	"testing"
)

func TestJWTManagerGenerateAndParseToken(t *testing.T) {
	manager := NewJWTManager("secret")

	token, err := manager.GenerateToken(DummyUserID.String(), domain.RoleUser)
	if err != nil {
		t.Fatalf("GenerateToken returned error: %v", err)
	}

	claims, err := manager.ParseToken(token)
	if err != nil {
		t.Fatalf("ParseToken returned error: %v", err)
	}
	if claims.UserID != DummyUserID.String() {
		t.Fatalf("unexpected user id: %s", claims.UserID)
	}
	if claims.Role != domain.RoleUser {
		t.Fatalf("unexpected role: %s", claims.Role)
	}
}

func TestJWTManagerRejectsInvalidToken(t *testing.T) {
	manager := NewJWTManager("secret")

	if _, err := manager.ParseToken("invalid-token"); err == nil {
		t.Fatal("expected parse error for invalid token")
	}
}
