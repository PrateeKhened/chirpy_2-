package main

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/prateekkhenedcodes/chirpy_2/internal/auth"
)

func (cfg *apiConfig) login(w http.ResponseWriter, r *http.Request) {
	type parameters struct {
		Email            string `json:"email"`
		Password         string `json:"password"`
		ExpiresInSeconds *int   `json:"expires_in_seconds"`
	}

	params := parameters{}
	err := json.NewDecoder(r.Body).Decode(&params)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't decode parameters", err)
		return
	}

	dbUser, err := cfg.dbQ.GetPassword(r.Context(), params.Email)
	if err != nil {
		respondWithError(w, 401, "could not get the hashed password from the database or wrong email", err)
		return
	}

	yes, err := auth.CheckPasswordHash(params.Password, dbUser.HashedPassword)
	if err != nil {
		respondWithError(w, 401, "could not compare the hash and password", err)
		return
	}
	if !yes {
		respondWithError(w, 401, "the password and hash does not match", err)
		return
	}
	var expireTime int
	if params.ExpiresInSeconds == nil {
		expireTime = 3600
	} else if *params.ExpiresInSeconds > 3600 {
		expireTime = 3600
	} else {
		expireTime = *params.ExpiresInSeconds
	}

	token, err := auth.MakeJWT(dbUser.ID, cfg.jwtSecret, time.Duration(expireTime)*time.Second)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "could not create a JWT token", err)
		return
	}

	respondWithJSON(w, 200, User{
		ID:        dbUser.ID,
		CreatedAt: dbUser.CreatedAt,
		UpdatedAt: dbUser.UpdatedAt,
		Email:     dbUser.Email,
		Token:     token,
	})
}
