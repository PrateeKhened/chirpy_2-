package auth

import (
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestMakeAndValidateJWT(t *testing.T) {
	userID := uuid.New()
	secret := "test-secret"
	expiresIn := time.Hour

	token, err := MakeJWT(userID, secret, expiresIn)
	if err != nil {
		t.Fatalf("MakeJWT failed: %v", err)
	}

	validatedUserID, err := ValidateJWT(token, secret)
	if err != nil {
		t.Fatalf("ValidateJWT failed: %v", err)
	}

	if validatedUserID != userID {
		t.Errorf("expected userID %v, got %v", userID, validatedUserID)
	}
}

func TestValidateJWT_InvalidToken(t *testing.T) {
	secret := "test-secret"

	_, err := ValidateJWT("invalid-token", secret)
	if err == nil {
		t.Error("ValidateJWT should have failed for an invalid token, but it didn't")
	}
}

func TestValidateJWT_WrongSecret(t *testing.T) {
	userID := uuid.New()
	secret1 := "test-secret-1"
	secret2 := "test-secret-2"
	expiresIn := time.Hour

	token, err := MakeJWT(userID, secret1, expiresIn)
	if err != nil {
		t.Fatalf("MakeJWT failed: %v", err)
	}

	_, err = ValidateJWT(token, secret2)
	if err == nil {
		t.Error("ValidateJWT should have failed for a token with the wrong secret, but it didn't")
	}
}

func TestValidateJWT_ExpiredToken(t *testing.T) {
	userID := uuid.New()
	secret := "test-secret"
	expiresIn := -time.Hour

	token, err := MakeJWT(userID, secret, expiresIn)
	if err != nil {
		t.Fatalf("MakeJWT failed: %v", err)
	}

	_, err = ValidateJWT(token, secret)
	if err == nil {
		t.Error("ValidateJWT should have failed for an expired token, but it didn't")
	}
}
