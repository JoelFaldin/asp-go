package api

import (
	"asp-go/internal/storage"
	"context"
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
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
		query := req.URL.Query().Get("q")

		sites := s.Db.GetSites(ctx, query)

		response := SitesResponse{
			Sites: sites,
		}

		w.WriteHeader(200)
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(response)
	}
}

// Handler para el router.
// Devuelve un único sitio junto a sus datos:
func (s *DbStore) Site(ctx context.Context) http.HandlerFunc {
	return func(w http.ResponseWriter, req *http.Request) {
		domain := chi.URLParam(req, "site")

		site := s.Db.GetOneSite(ctx, domain)

		response := SiteResponse{
			Site: site,
		}

		w.WriteHeader(200)
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(response)
	}
}

// Handler para el router.
// Devuelve stats generales de los escaneos:
func (s *DbStore) OverView(ctx context.Context) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		totalSites := s.Db.GetTotalSites(ctx)
		totalScans := s.Db.GetTotalScans(ctx)
		failedScans := s.Db.GetFailedScans(ctx)

		successRate := 100 - (float32(failedScans)*100)/float32(totalScans)

		response := OverviewResponse{
			TotalSites:  totalSites,
			TotalScans:  totalScans,
			SuccessRate: successRate,
		}

		w.WriteHeader(200)
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(response)
	}
}

// Handler para el router.
// Procesa las tecnologías de la tabla scans:
func (s *DbStore) Technologies(ctx context.Context) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		rankings := s.Db.GetTechnologies(ctx)

		w.WriteHeader(200)
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(rankings)
	}
}
