package main

import (
	"errors"
	"strings"
)

func handlerChirpsValidate(str string) (string, error) {
	const maxChirpLength = 140
	if len(str) > maxChirpLength {
		return "", errors.New("lenght is more than 140 characters")
	}

	return profaneClean(str), nil
}
func profaneClean(s string) string {
	pwords := []string{
		"kerfuffle",
		"sharbert",
		"fornax",
	}
	sslice := strings.Split(s, " ")

	for i, word := range sslice {
		for _, pword := range pwords {
			if strings.ToLower(word) == pword {
				sslice[i] = "****"
			}
		}
	}
	return strings.Join(sslice, " ")
}
