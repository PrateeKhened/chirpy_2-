package main

import "net/http"

func (cfg *apiConfig) handlerChirpsListAll(w http.ResponseWriter, r *http.Request) {
	allChirps, err := cfg.dbQ.ListChirps(r.Context())
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "could not list the chirps", err)
		return
	}

	chirps := []Chirp{}
	for _, dbChirp := range allChirps {
		chirps = append(chirps, Chirp{
			ID:        dbChirp.ID,
			CreatedAt: dbChirp.CreatedAt,
			UpdatedAt: dbChirp.UpdatedAt,
			UserID:    dbChirp.UserID,
			Body:      dbChirp.Body,
		})
	}

	respondWithJSON(w, 200, chirps)
}
