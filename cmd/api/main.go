package main

import (
	"fmt"
	"net/http"

	"github.com/go-chi/chi/v5"
)

func health(w http.ResponseWriter, req *http.Request) {
	w.WriteHeader(200)
	w.Write([]byte("healthy"))
}

func main() {
	r := chi.NewRouter()
	r.Get("/health", health)

	err := http.ListenAndServe(":8080", r)
	if err != nil {
		fmt.Println(err)
	}
}
