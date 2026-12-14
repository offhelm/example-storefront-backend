package main

import (
	"database/sql"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"strconv"

	_ "github.com/jackc/pgx/v5/stdlib"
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

func openStore(url string) *sql.DB {
	db, err := sql.Open("pgx", url)
	if err != nil {
		log.Fatalf("database error=%v", err)
	}
	if _, err := db.Exec(`CREATE TABLE IF NOT EXISTS orders (id integer PRIMARY KEY, item text NOT NULL, status text NOT NULL)`); err != nil {
		log.Fatalf("database error=%v", err)
	}
	var count int
	if err := db.QueryRow(`SELECT count(*) FROM orders`).Scan(&count); err != nil {
		log.Fatalf("database error=%v", err)
	}
	if count == 0 {
		for _, o := range orders {
			if _, err := db.Exec(`INSERT INTO orders (id, item, status) VALUES ($1, $2, $3)`, o.ID, o.Item, o.Status); err != nil {
				log.Fatalf("database error=%v", err)
			}
		}
	}
	return db
}

func listOrders(db *sql.DB) ([]order, error) {
	rows, err := db.Query(`SELECT id, item, status FROM orders ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := []order{}
	for rows.Next() {
		var id int
		var o order
		if err := rows.Scan(&id, &o.Item, &o.Status); err != nil {
			return nil, err
		}
		o.ID = strconv.Itoa(id)
		list = append(list, o)
	}
	return list, rows.Err()
}

func addOrder(db *sql.DB, item string) (order, error) {
	var id int
	err := db.QueryRow(`INSERT INTO orders (id, item, status) SELECT coalesce(max(id), 1000) + 1, $1, 'new' FROM orders RETURNING id`, item).Scan(&id)
	return order{ID: strconv.Itoa(id), Item: item, Status: "new"}, err
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("encode error=%v", err)
	}
}

type statusWriter struct {
	http.ResponseWriter
	status int
}

func (w *statusWriter) WriteHeader(status int) {
	w.status = status
	w.ResponseWriter.WriteHeader(status)
}

func logged(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		sw := &statusWriter{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(sw, r)
		log.Printf("request method=%s path=%s status=%d", r.Method, r.URL.Path, sw.status)
	})
}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	logLevel := os.Getenv("LOG_LEVEL")
	if logLevel == "" {
		logLevel = "info"
	}

	var db *sql.DB

	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	mux.HandleFunc("GET /orders", func(w http.ResponseWriter, _ *http.Request) {
		if db == nil {
			writeJSON(w, http.StatusOK, orders)
			return
		}
		list, err := listOrders(db)
		if err != nil {
			log.Printf("database error=%v", err)
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "database"})
			return
		}
		writeJSON(w, http.StatusOK, list)
	})
	mux.HandleFunc("POST /orders", func(w http.ResponseWriter, r *http.Request) {
		if db == nil {
			writeJSON(w, http.StatusNotImplemented, map[string]string{"error": "no database"})
			return
		}
		var in struct {
			Item string `json:"item"`
		}
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil || in.Item == "" {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "item is necessary"})
			return
		}
		o, err := addOrder(db, in.Item)
		if err != nil {
			log.Printf("database error=%v", err)
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "database"})
			return
		}
		writeJSON(w, http.StatusCreated, o)
	})

	log.SetFlags(0)
	log.Printf("api listening port=%s log_level=%s", port, logLevel)
	if os.Getenv("PAYMENT_KEY") != "" {
		log.Print("payment key: set")
	}
	if url := os.Getenv("ORDERS_DB_URL"); url != "" {
		db = openStore(url)
		log.Print("store: database")
	}
	log.Fatal(http.ListenAndServe(":"+port, logged(mux)))
}
