package main

import (
	"net/http"

	"github.com/prateekkhenedcodes/chirpy_2/internal/auth"
)

func (cfg *apiConfig) revoke(w http.ResponseWriter, r *http.Request) {
	refreshToken, err := auth.GetBearerToken(r.Header)
	if err != nil {
		respondWithError(w, 401, "could not get the refresh token from the Authorization header", err)
		return
	}
	_, err = cfg.dbQ.RevokeRefreshToken(r.Context(), refreshToken)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "could not revoke the refresh token in the database", err)
		return
	}
	respondWithJSON(w, 204, nil)
}
