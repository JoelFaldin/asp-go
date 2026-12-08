package main

import (
	"asp-go/internal/api"
	"asp-go/internal/storage"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"net/http"
	"os"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
)

func main() {
	// Contexto principal:
	ctx := context.Background()

	// Inicializar godotenv:
	err := godotenv.Load()
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		log.Fatalf("configuring env: %w", err)
	}

	// Inicializar la db:
	pool, err := pgxpool.New(ctx, os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatalf("Couldnt connect to postgres database: %v", err)
	}
	defer pool.Close()

	err = pool.Ping(ctx)
	if err != nil {
		log.Fatalf("connecting to db: %w", err)
	}

	fmt.Println("Database connected!")

	conn := storage.NewApiStore(pool)
	dbStore := &api.DbStore{
		Db: conn,
	}

	r := chi.NewRouter()
	r.Get("/health", api.Health)
	r.Get("/api/sites", dbStore.Sites(ctx))
	r.Get("/api/sites/{site}", dbStore.Site(ctx))
	r.Get("/api/stats/overview", dbStore.OverView(ctx))
	r.Get("/api/stats/technologies", dbStore.Technologies(ctx))

	err = http.ListenAndServe(":8080", r)
	if err != nil {
		fmt.Println(err)
	}
}
