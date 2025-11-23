package main

import (
	"encoding/json"
	"net/http"

	"github.com/google/uuid"
	"github.com/prateekkhenedcodes/chirpy_2/internal/auth"
)

func (cfg *apiConfig) webHookChirp(w http.ResponseWriter, r *http.Request) {
	type parameters struct {
		Event string `json:"event"`
		Data  struct {
			UserID string `json:"user_id"`
		} `json:"data"`
	}

	apiKey, err := auth.GetAPIKey(r.Header)
	if err != nil {
		respondWithError(w, 401, "could not find the apikey", err)
		return
	}

	if apiKey != cfg.polkaKey {
		respondWithError(w, 401, "varification failed for apikeys", err)
		return
	}

	var params parameters
	if err := json.NewDecoder(r.Body).Decode(&params); err != nil {
		respondWithError(w, http.StatusInternalServerError, "could not decode the parameters", err)
		return
	}

	if params.Event != "user.upgraded" {
		respondWithJSON(w, 204, nil)
		return
	}

	id, err := uuid.Parse(params.Data.UserID)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "could not convert to uuid", err)
		return
	}

	_, err = cfg.dbQ.UpdateChirpRed(r.Context(), id)
	if err != nil {
		respondWithError(w, 404, "could not update the membership", err)
		return
	}

	respondWithJSON(w, 204, nil)
}
