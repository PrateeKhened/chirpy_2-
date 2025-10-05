package auth

import (
	"testing"
)

func TestHashPassword(t *testing.T) {
	password := "password"
	hash, err := HashPassword(password)
	if err != nil {
		t.Errorf("HashPassword() error = %v", err)
		return
	}
	if hash == "" {
		t.Error("HashPassword() hash is empty")
	}
	if hash == password {
		t.Error("HashPassword() hash is the same as password")
	}
}

func TestComparePasswordAndHash(t *testing.T) {
	password := "password"
	hash, err := HashPassword(password)
	if err != nil {
		t.Errorf("HashPassword() error = %v", err)
		return
	}

	match, err := CheckPasswordHash(password, hash)
	if err != nil {
		t.Errorf("CheckPasswordHash() error = %v", err)
		return
	}
	if !match {
		t.Error("CheckPasswordHash() match is false")
	}

	match, err = CheckPasswordHash("wrongpassword", hash)
	if err != nil {
		t.Errorf("CheckPasswordHash() error = %v", err)
		return
	}
	if match {
		t.Error("CheckPasswordHash() match is true for wrong password")
	}

	_, err = CheckPasswordHash(password, "invalidhash")
	if err == nil {
		t.Error("CheckPasswordHash() error is nil for invalid hash")
	}
}
