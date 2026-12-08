package storage

import (
	"context"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
)

type ApiStore struct {
	pool *pgxpool.Pool
}

type SiteRow struct {
	Id              int    `json:"id"`
	Domain          string `json:"domain"`
	First_seen_at   string `json:"firstSeenAt"`
	Last_scanned_at string `json:"lastScannedAt"`
}

// Inicializa la db para la api:
func NewApiStore(pool *pgxpool.Pool) *ApiStore {
	return &ApiStore{pool: pool}
}

// Obtiene una lista de sitios de la db:
func (apiStore *ApiStore) GetSites(ctx context.Context, query string) ([]SiteRow, error) {
	rows, err := apiStore.pool.Query(ctx, "SELECT id, domain, first_seen_at::text, last_scanned_at::text FROM sites WHERE domain LIKE '%' || $1 || '%'", query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var rowSlice []SiteRow
	for rows.Next() {
		var r SiteRow
		err := rows.Scan(&r.Id, &r.Domain, &r.First_seen_at, &r.Last_scanned_at)
		if err != nil {
			return nil, err
		}

		rowSlice = append(rowSlice, r)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return rowSlice, nil
}

// Obtiene los datos de un único sitio:
func (apiStore *ApiStore) GetOneSite(ctx context.Context, domain string) (SiteRow, error) {
	row := apiStore.pool.QueryRow(ctx, "SELECT id, domain, first_seen_at::text, last_scanned_at::text FROM sites WHERE domain LIKE '%' || $1 || '%'", domain)

	var r SiteRow
	err := row.Scan(&r.Id, &r.Domain, &r.First_seen_at, &r.Last_scanned_at)
	if err != nil {
		if strings.Contains(err.Error(), "no rows in result set") {
			return SiteRow{}, nil
		} else {
			return SiteRow{}, err
		}
	}

	return r, nil
}

type StatusCount struct {
	TotalSites  int64
	TotalScans  int64
	FailedScans int64
}

// Obtiene total de sitios guardados, total de escaneos y total de escaneos con status_code != 200:
func (apiStore *ApiStore) GetOverview(ctx context.Context) (StatusCount, error) {
	res := apiStore.pool.QueryRow(ctx, `
		SELECT
			(SELECT COUNT(*) FROM sites) AS total_sites,
			COUNT(*) AS total_scans,
			COUNT(*) FILTER (WHERE status_code IS DISTINCT FROM 200) AS failed_scans
		FROM scans;
	`)

	var total_sites, total_scans, failed_scans int64
	err := res.Scan(&total_sites, &total_scans, &failed_scans)
	if err != nil {
		return StatusCount{}, err
	}

	return StatusCount{TotalSites: total_sites, TotalScans: total_scans, FailedScans: failed_scans}, nil

}

type TechRanking struct {
	Name  string `json:"name"`
	Total int    `json:"total"`
}

// Obtiene las tecnologías más usadas de la tabla scans:
func (apiStore *ApiStore) GetTechnologies(ctx context.Context) ([]TechRanking, error) {
	rows, err := apiStore.pool.Query(ctx, `
		SELECT DISTINCT
			elem ->> 'name' as tech_name,
			COUNT(*) AS total
		FROM scans,
			jsonb_array_elements(detections) AS elem
		WHERE elem ->> 'name' IS NOT NULL
		GROUP BY elem ->> 'name'
		ORDER BY total DESC, tech_name ASC
		LIMIT 3
		`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var total []TechRanking
	for rows.Next() {
		var item TechRanking
		if err = rows.Scan(&item.Name, &item.Total); err != nil {
			return nil, err
		}

		total = append(total, item)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return total, nil
}
