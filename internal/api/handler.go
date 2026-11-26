package api

import (
	"asp-go/internal/storage"
	"context"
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
		s.Db.GetSites(ctx)
	}
}
