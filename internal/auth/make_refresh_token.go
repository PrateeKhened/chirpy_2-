package auth

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
)

func MakeRefreshToken() (string, error) {
	b := make([]byte, 32)
	_, err := rand.Read(b)
	if err != nil {
		return "", errors.New("could not generate random data of 32 bytes")
	}

	str := hex.EncodeToString(b)
	return str, nil
}
