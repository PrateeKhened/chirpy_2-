package main

import (
	"net/http"
	"time"

	"github.com/prateekkhenedcodes/chirpy_2/internal/auth"
)

type Token struct {
	Token string `json:"token"`
}

func (cfg *apiConfig) refresh(w http.ResponseWriter, r *http.Request) {

	refreshToken, err := auth.GetBearerToken(r.Header)
	if err != nil {
		respondWithError(w, 401, "could not get the refresh token from the Authorization header", err)
		return
	}

	dbToken, err := cfg.dbQ.GetRefreshToken(r.Context(), refreshToken)
	if err != nil {
		respondWithError(w, 401, "could not get the token from the database", err)
		return
	}

	yes := dbToken.ExpiresAt.After(time.Now())
	if !yes {
		respondWithError(w, 401, "the refresh token is expired", err)
		return
	}

	if dbToken.RevokedAt.Valid {
		respondWithError(w, 401, "the refresh token is revoked", err)
		return
	}

	token, err := auth.MakeJWT(dbToken.UserID, cfg.jwtSecret, time.Hour)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "could not make a jwt token ", err)
		return
	}

	respondWithJSON(w, 200, Token{
		Token: token,
	})
}
