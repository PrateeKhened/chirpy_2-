package main

import (
	"encoding/json"
	"net/http"

	"github.com/prateekkhenedcodes/chirpy_2/internal/auth"
	"github.com/prateekkhenedcodes/chirpy_2/internal/database"
)

func (cfg *apiConfig) updatePassEmail(w http.ResponseWriter, r *http.Request) {
	type parameters struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	refreshToken, err := auth.GetBearerToken(r.Header)
	if err != nil {
		respondWithError(w, 401, "could not get the refresh token from the Authorisation header", err)
		return
	}

	UserID, err := auth.ValidateJWT(refreshToken, cfg.jwtSecret)
	if err != nil {
		respondWithError(w, 401, "could not validate the jwt token", err)
		return
	}

	decoder := json.NewDecoder(r.Body)
	params := parameters{}
	err = decoder.Decode(&params)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Could not decode parameters", err)
		return
	}
	hash, err := auth.HashPassword(params.Password)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "could not hash the password", err)
		return
	}

	retDb, err := cfg.dbQ.UpdatePassEmail(r.Context(), database.UpdatePassEmailParams{
		Email:          params.Email,
		HashedPassword: hash,
		ID:             UserID,
	})

	respondWithJSON(w, 200, User{
		ID:          retDb.ID,
		CreatedAt:   retDb.CreatedAt,
		UpdatedAt:   retDb.UpdatedAt,
		Email:       params.Email,
		IsChirpyRed: retDb.IsChirpyRed,
	})
}
