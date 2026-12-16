// handler_validate.go
package main

import (
	"encoding/json"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
)

type User struct {
	ID        uuid.UUID `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Email     string    `json:"email"`
}

func (cfg *apiConfig) handlerValidateChirp(w http.ResponseWriter, req *http.Request) {
	// Decode JSON
	type paramaters struct {
		Body string `json:"body"`
	}

	type returnVals struct {
		Body string `json:"cleaned_body"`
	}

	decoder := json.NewDecoder(req.Body)
	params := paramaters{}
	err := decoder.Decode(&params)
	if err != nil {
		respondWithError(w, 500, "Something went wrong")
		return
	}
	if len(params.Body) > 140 {
		respondWithError(w, 400, "Chirp is too long")
		return
	}

	// Start here
	cleanedBody := getCleanedBody(params.Body)
	respondWithJSON(w, http.StatusOK, returnVals{Body: cleanedBody})

}

func getCleanedBody(body string) string {
	bannedWords := []string{"kerfuffle", "sharbert", "fornax"}
	splitedBody := strings.Split(body, " ")

	for i, word := range splitedBody {
		if slices.Contains(bannedWords, strings.ToLower(word)) {
			splitedBody[i] = "****"
		}

	}
	return strings.Join(splitedBody, " ")
}
