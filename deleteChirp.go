package main

import (
	"net/http"

	"github.com/google/uuid"
	"github.com/prateekkhenedcodes/chirpy_2/internal/auth"
)

func (cfg *apiConfig) deleteChirp(w http.ResponseWriter, r *http.Request) {

	refreshToken, err := auth.GetBearerToken(r.Header)
	if err != nil {
		respondWithError(w, 401, "could not get the jwt token from the authorization header", err)
		return
	}

	userID, err := auth.ValidateJWT(refreshToken, cfg.jwtSecret)
	if err != nil {
		respondWithError(w, 403, "could not validate the jwt token", err)
		return
	}

	id := r.PathValue("chirpID")

	uuidVal, err := uuid.Parse(id)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "could not convert the string id to uuid", err)
		return
	}

	retUserID, err := cfg.dbQ.GetUserIDByChirpID(r.Context(), uuidVal)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "could not get the userId with the chirp id", err)
		return
	}
	if userID != retUserID.UserID {
		respondWithError(w, 403, "could not match the userid in the header and the userid of the chirp", err)
		return
	}

	err = cfg.dbQ.DeleteChirp(r.Context(), uuidVal)
	if err != nil {
		respondWithError(w, 404, "could not delete the chirp", err)
		return
	}

	respondWithJSON(w, 204, nil)
}
