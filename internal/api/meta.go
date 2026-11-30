package api

import "asp-go/internal/storage"

type SitesResponse struct {
	Sites []storage.SiteRow `json:"sites"`
}

type SiteResponse struct {
	Site storage.SiteRow `json:"site"`
}

type OverviewResponse struct {
	TotalSites  int     `json:"totalSites"`
	TotalScans  int     `json:"totalScans"`
	SuccessRate float32 `json:"successRate"`
}
