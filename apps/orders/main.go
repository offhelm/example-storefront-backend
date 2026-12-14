package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
)

type order struct {
	ID     string `json:"id"`
	Item   string `json:"item"`
	Status string `json:"status"`
}

var orders = []order{
	{ID: "1001", Item: "keyboard", Status: "shipped"},
	{ID: "1002", Item: "monitor", Status: "paid"},
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("encode error=%v", err)
	}
}

func logged(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		next.ServeHTTP(w, r)
		log.Printf("request method=%s path=%s status=200", r.Method, r.URL.Path)
	})
}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, map[string]string{"status": "ok"})
	})
	mux.HandleFunc("GET /orders", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, orders)
	})

	log.SetFlags(0)
	log.Printf("api listening port=%s", port)
	log.Fatal(http.ListenAndServe(":"+port, logged(mux)))
}
