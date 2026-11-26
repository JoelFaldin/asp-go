package storage

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
)

type ApiStore struct {
	conn *pgx.Conn
}

// Inicializa la db para la api:
func NewConn(conn *pgx.Conn) *ApiStore {
	return &ApiStore{conn: conn}
}

func (apiStore *ApiStore) GetSites(ctx context.Context) {
	rows := apiStore.conn.QueryRow(ctx, "select * from sites")
	fmt.Println(rows)
}
