package main

import (
	"net/http"
	"sort"

	"github.com/google/uuid"
)

func (cfg *apiConfig) handlerChirpsListAll(w http.ResponseWriter, r *http.Request) {

	authorID := r.URL.Query().Get("author_id")
	sorter := r.URL.Query().Get("sort")

	uuidVal, _ := uuid.Parse(authorID)

	if authorID != "" {
		IDChirps, err := cfg.dbQ.GetChirpsByUserID(r.Context(), uuidVal)
		if err != nil {
			respondWithError(w, http.StatusInternalServerError, "coudl not find the chirps of that id", err)
			return
		}

		chirps := []Chirp{}
		for _, dbChirp := range IDChirps {
			chirps = append(chirps, Chirp{
				ID:        dbChirp.ID,
				CreatedAt: dbChirp.CreatedAt,
				UpdatedAt: dbChirp.UpdatedAt,
				UserID:    dbChirp.UserID,
				Body:      dbChirp.Body,
			})
		}

		if sorter == "desc" {
			sort.Slice(chirps, func(i int, j int) bool {
				return chirps[i].CreatedAt.After(chirps[j].CreatedAt)
			})
		}

		respondWithJSON(w, 200, chirps)
		return
	}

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

	if sorter == "desc" {
		sort.Slice(chirps, func(i int, j int) bool {
			return chirps[i].CreatedAt.After(chirps[j].CreatedAt)
		})
	}

	respondWithJSON(w, 200, chirps)
}
