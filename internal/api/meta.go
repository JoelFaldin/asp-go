package api

import "asp-go/internal/storage"

type SitesResponse struct {
	Sites []storage.SiteRow `json:"sites"`
}

type SiteResponse struct {
	Site storage.SiteRow `json:"site"`
}

type OverviewResponse struct {
	Total int `json:"total"`
}
