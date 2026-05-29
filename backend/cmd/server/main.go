package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/nicholassycz/deploy-roulette/internal/handlers"
)

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/verdict", handlers.Verdict)

	fmt.Println("deploy-roulette backend running on :8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}
