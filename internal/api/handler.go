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
	response := HealthResponse{
		Status: "healthy",
	}

	WriteResponse(w, 200, response)
}

// Handler para el router.
// Devuelve sitios guardados en la base de datos:
func (s *DbStore) Sites(ctx context.Context) http.HandlerFunc {
	return func(w http.ResponseWriter, req *http.Request) {
		query := req.URL.Query().Get("q")

		sites, err := s.Db.GetSites(ctx, query)
		if err != nil {
			WriteErrorResponse(w, 500, err)
			return
		}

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

		site, err := s.Db.GetOneSite(ctx, domain)
		if err != nil {
			WriteErrorResponse(w, 500, err)
			return
		}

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
		totalSites, sitesErr := s.Db.GetTotalSites(ctx)
		totalScans, scansErr := s.Db.GetTotalScans(ctx)
		failedScans, failedErr := s.Db.GetFailedScans(ctx)

		if sitesErr != nil {
			WriteErrorResponse(w, 500, sitesErr)
			return
		}
		if scansErr != nil {
			WriteErrorResponse(w, 500, scansErr)
			return
		}
		if failedErr != nil {
			WriteErrorResponse(w, 500, failedErr)
			return
		}

		if totalScans == 0 {
			response := OverviewResponse{
				Overview: OverviewData{
					TotalSites:  0,
					TotalScans:  0,
					SuccessRate: 0,
				},
			}

			WriteResponse(w, 200, response)
			return
		}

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
		rankings, err := s.Db.GetTechnologies(ctx)
		if err != nil {
			WriteErrorResponse(w, 500, err)
			return
		}

		response := TechnologiesResponse{
			Technologies: rankings,
		}

		WriteResponse(w, 200, response)
	}
}
