package main

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/prateekkhenedcodes/chirpy_2/internal/auth"
	"github.com/prateekkhenedcodes/chirpy_2/internal/database"
)

func (cfg *apiConfig) login(w http.ResponseWriter, r *http.Request) {
	type parameters struct {
		Email    string `json:"email"`
		Password string `json:"password"`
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

	token, err := auth.MakeJWT(dbUser.ID, cfg.jwtSecret, time.Hour)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "could not create a JWT token", err)
		return
	}

	refreshToken, err := auth.MakeRefreshToken()
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "could not create a refresh token", err)
		return
	}

	dbRefreshToken, err := cfg.dbQ.CreateRefreshToken(r.Context(), database.CreateRefreshTokenParams{
		Token:  refreshToken,
		UserID: dbUser.ID,
	})
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "could not get the refresh token from the database", err)
		return
	}

	respondWithJSON(w, 200, User{
		ID:           dbUser.ID,
		CreatedAt:    dbUser.CreatedAt,
		UpdatedAt:    dbUser.UpdatedAt,
		Email:        dbUser.Email,
		Token:        token,
		RefreshToken: dbRefreshToken.Token,
		IsChirpyRed:  dbUser.IsChirpyRed,
	})
}
