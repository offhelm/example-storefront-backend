package main

import (
	"encoding/json"
	"html/template"
	"log"
	"net/http"
	"os"
	"time"
)

type order struct {
	ID     string `json:"id"`
	Item   string `json:"item"`
	Status string `json:"status"`
}

var page = template.Must(template.New("page").Parse(`<!doctype html>
<title>Shop</title>
<h1>Orders</h1>
<ul>{{range .}}
  <li>{{.ID}}: {{.Item}} ({{.Status}})</li>{{end}}
</ul>
`))

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	ordersURL := os.Getenv("ORDERS_URL")
	client := &http.Client{Timeout: 5 * time.Second}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"status":"ok"}` + "\n"))
	})
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, _ *http.Request) {
		resp, err := client.Get(ordersURL + "/orders")
		if err != nil {
			log.Printf("orders call error=%v", err)
			http.Error(w, "the orders API does not answer", http.StatusBadGateway)
			return
		}
		defer resp.Body.Close()
		var orders []order
		if err := json.NewDecoder(resp.Body).Decode(&orders); err != nil {
			log.Printf("orders decode error=%v", err)
			http.Error(w, "the orders API gave an answer that is not correct", http.StatusBadGateway)
			return
		}
		log.Printf("orders call url=%s count=%d", ordersURL, len(orders))
		page.Execute(w, orders)
	})

	log.SetFlags(0)
	log.Printf("web app listening port=%s orders=%s", port, ordersURL)
	log.Fatal(http.ListenAndServe(":"+port, mux))
}
