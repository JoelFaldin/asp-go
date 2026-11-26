package storage

import (
	"context"
	"fmt"
	"log"

	"github.com/jackc/pgx/v5"
)

type ApiStore struct {
	conn *pgx.Conn
}

type SiteRow struct {
	Id              int
	Domain          string
	First_seen_at   string
	Last_scanned_at string
}

// Inicializa la db para la api:
func NewConn(conn *pgx.Conn) *ApiStore {
	return &ApiStore{conn: conn}
}

// Obtiene una lista de sitios de la db:
func (apiStore *ApiStore) GetSites(ctx context.Context) []SiteRow {
	rows, err := apiStore.conn.Query(ctx, "SELECT id, domain, first_seen_at::text, last_scanned_at::text FROM sites")
	if err != nil {
		fmt.Println(err)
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
