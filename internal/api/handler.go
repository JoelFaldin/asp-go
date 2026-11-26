package api

import (
	"asp-go/internal/storage"
	"context"
	"encoding/json"
	"net/http"
)

type DbStore struct {
	Db *storage.ApiStore
}

// Handler para el router.
// Devuelve "healthy" si el servidor está corriendo:
func Health(w http.ResponseWriter, req *http.Request) {
	w.WriteHeader(200)
	w.Write([]byte("healthy"))
}

// Handler para el router.
// Devuelve sitios guardados en la base de datos:
func (s *DbStore) Sites(ctx context.Context) http.HandlerFunc {
	return func(w http.ResponseWriter, req *http.Request) {
		sites := s.Db.GetSites(ctx)

		response := SiteResponse{
			Sites: sites,
		}

		w.WriteHeader(200)
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(response)
	}
}
