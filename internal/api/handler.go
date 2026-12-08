package api

import (
	"asp-go/internal/storage"
	"context"
	"net/http"

	"github.com/go-chi/chi/v5"
)

type DbStore struct {
	Db *storage.ApiStore
}

type OverviewData struct {
	TotalSites  int     `json:"totalSites"`
	TotalScans  int     `json:"totalScans"`
	SuccessRate float32 `json:"successRate"`
}

// Handler para el router.
// Devuelve "healthy" si el servidor está corriendo:
func Health(w http.ResponseWriter, req *http.Request) {
	WriteResponse(w, 200, []byte("healthy"))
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

		WriteResponse(w, 200, response)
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

		WriteResponse(w, 200, response)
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
			Overview: OverviewData{
				TotalSites:  totalSites,
				TotalScans:  totalScans,
				SuccessRate: successRate,
			},
		}

		WriteResponse(w, 200, response)
	}
}

// Handler para el router.
// Procesa las tecnologías de la tabla scans:
func (s *DbStore) Technologies(ctx context.Context) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		rankings := s.Db.GetTechnologies(ctx)

		response := TechnologiesResponse{
			Technologies: rankings,
		}

		WriteResponse(w, 200, response)
	}
}
