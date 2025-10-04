package main

import (
	"net/http"

	"github.com/google/uuid"
)

func (cfg *apiConfig) handlerChirp(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("chirpID")

	uuidVal, err := uuid.Parse(id)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldnot convert the string id to uuid", err)
		return
	}

	dbChirp, err := cfg.dbQ.GetChirp(r.Context(), uuidVal)
	if err != nil {
		respondWithError(w, 404, "could not get the chirp for the specific id", err)
		return
	}

	respondWithJSON(w, 200, Chirp{
		ID:        dbChirp.ID,
		CreatedAt: dbChirp.CreatedAt,
		UpdatedAt: dbChirp.UpdatedAt,
		Body:      dbChirp.Body,
		UserID:    dbChirp.UserID,
	})
}
