package main

import (
	"fmt"
	"lead-challenge/internal/adapters"
	"net/http"
)

func main() {
	mux := http.NewServeMux()
	adapters.RegisterRoutes(mux)

	fmt.Println("Servidor rodando em http://localhost:8080")
	http.ListenAndServe(":8080", mux)
}
