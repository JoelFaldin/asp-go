package api

import "asp-go/internal/storage"

type SiteResponse struct {
	Sites []storage.SiteRow `json:"sites"`
}
