// handler_validate.go
package main

import (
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
