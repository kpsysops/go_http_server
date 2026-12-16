// reset.go
package main

import (
	"net/http"
)

func (cfg *apiConfig) ResetMetrics(w http.ResponseWriter, req *http.Request) {
	if cfg.platform != "dev" {
		respondWithError(w, 403, "This is not dev")
		return
	}

	err := cfg.db.DeleteAllUser(req.Context())
	if err != nil {
		respondWithError(w, 500, "Couldn't delete users")
		return
	}
	cfg.fileserverHits.Store(0)
	w.WriteHeader(http.StatusOK)
}
