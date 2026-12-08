package storage

import (
	"context"
	"log"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
)

type ApiStore struct {
	pool *pgxpool.Pool
}

type SiteRow struct {
	Id              int
	Domain          string
	First_seen_at   string
	Last_scanned_at string
}

// Inicializa la db para la api:
func NewApiStore(pool *pgxpool.Pool) *ApiStore {
	return &ApiStore{pool: pool}
}

// Obtiene una lista de sitios de la db:
func (apiStore *ApiStore) GetSites(ctx context.Context, query string) []SiteRow {
	rows, err := apiStore.pool.Query(ctx, "SELECT id, domain, first_seen_at::text, last_scanned_at::text FROM sites WHERE domain LIKE '%' || $1 || '%'", query)
	if err != nil {
		log.Fatal(err)
	}
	defer rows.Close()

	var rowSlice []SiteRow
	for rows.Next() {
		var r SiteRow
		err := rows.Scan(&r.Id, &r.Domain, &r.First_seen_at, &r.Last_scanned_at)
		if err != nil {
			log.Fatal(err)
		}

		rowSlice = append(rowSlice, r)
	}

	if err := rows.Err(); err != nil {
		log.Fatal(err)
	}

	return rowSlice
}

// Obtiene los datos de un único sitio:
func (apiStore *ApiStore) GetOneSite(ctx context.Context, domain string) SiteRow {
	row := apiStore.pool.QueryRow(ctx, "SELECT id, domain, first_seen_at::text, last_scanned_at::text FROM sites WHERE domain LIKE '%' || $1 || '%'", domain)

	var r SiteRow
	err := row.Scan(&r.Id, &r.Domain, &r.First_seen_at, &r.Last_scanned_at)
	if err != nil {
		if strings.Contains(err.Error(), "no rows in result set") {
			return SiteRow{}
		} else {
			log.Fatal(err)
		}
	}

	return r
}

// Obtiene el total de sitios guardados:
func (apiStore *ApiStore) GetTotalSites(ctx context.Context) int {
	total := apiStore.pool.QueryRow(ctx, "SELECT COUNT(*) FROM sites")

	var r int
	err := total.Scan(&r)
	if err != nil {
		log.Fatal(err)
	}

	return r
}

// Obtiene el total de escaneos:
func (apiStore *ApiStore) GetTotalScans(ctx context.Context) int {
	total := apiStore.pool.QueryRow(ctx, "SELECT COUNT(*) FROM scans")

	var r int
	err := total.Scan(&r)
	if err != nil {
		log.Fatal(err)
	}

	return r
}

// Obtiene escaneos con status_code distinto a 200:
func (apiStore *ApiStore) GetFailedScans(ctx context.Context) int {
	count := apiStore.pool.QueryRow(ctx, "SELECT COUNT(*) FROM scans WHERE status_code IS DISTINCT FROM 200")

	var r int
	err := count.Scan(&r)
	if err != nil {
		log.Fatal(err)
	}

	return r
}

type TechRanking struct {
	Name  string `json:"name"`
	Total int    `json:"total"`
}

// Obtiene las tecnologías más usadas de la tabla scans:
func (apiStore *ApiStore) GetTechnologies(ctx context.Context) []TechRanking {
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
		log.Fatal(err)
	}
	defer rows.Close()

	var total []TechRanking
	for rows.Next() {
		var item TechRanking
		if err = rows.Scan(&item.Name, &item.Total); err != nil {
			log.Fatal(err)
		}

		total = append(total, item)
	}

	if err = rows.Err(); err != nil {
		log.Fatal(err)
	}

	return total
}
