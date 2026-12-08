package api

import "asp-go/internal/storage"

type SitesResponse struct {
	Sites []storage.SiteRow `json:"sites"`
}

type SiteResponse struct {
	Site storage.SiteRow `json:"site"`
}

type OverviewResponse struct {
	Overview OverviewData `json:"overview"`
}

type TechnologiesResponse struct {
	Technologies []storage.TechRanking `json:"technologies"`
}
