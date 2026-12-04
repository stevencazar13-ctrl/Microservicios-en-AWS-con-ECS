package main

import (
	"database/sql"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"

	_ "modernc.org/sqlite"
)

type Order struct {
	ID           int64   `json:"id"`
	CustomerName string  `json:"customer_name"`
	Item         string  `json:"item"`
	Quantity     int     `json:"quantity"`
	Total        float64 `json:"total"`
	Status       string  `json:"status"`
}

var (
	db     *sql.DB
	dbPath string
)

func initDB() {
	if err := os.MkdirAll(filepath.Dir(dbPath), 0755); err != nil {
		log.Fatalf("error creating data dir: %v", err)
	}

	var err error
	db, err = sql.Open("sqlite", dbPath)
	if err != nil {
		log.Fatalf("error opening db: %v", err)
	}

	query := `
	CREATE TABLE IF NOT EXISTS orders (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		customer_name TEXT NOT NULL,
		item TEXT NOT NULL,
		quantity INTEGER NOT NULL,
		total REAL NOT NULL,
		status TEXT NOT NULL DEFAULT 'pending'
	);`
	if _, err := db.Exec(query); err != nil {
		log.Fatalf("error creating table: %v", err)
	}
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{
		"status":  "ok",
		"service": "orders-api",
		"db_path": dbPath,
	})
}

func createOrderHandler(w http.ResponseWriter, r *http.Request) {
	var o Order
	if err := json.NewDecoder(r.Body).Decode(&o); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON"})
		return
	}
	if o.CustomerName == "" || o.Item == "" || o.Quantity <= 0 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "customer_name, item, and quantity > 0 are required"})
		return
	}
	if o.Status == "" {
		o.Status = "pending"
	}

	res, err := db.Exec(
		"INSERT INTO orders (customer_name, item, quantity, total, status) VALUES (?, ?, ?, ?, ?)",
		o.CustomerName, o.Item, o.Quantity, o.Total, o.Status,
	)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	o.ID, _ = res.LastInsertId()
	writeJSON(w, http.StatusCreated, o)
}

func listOrdersHandler(w http.ResponseWriter, r *http.Request) {
	rows, err := db.Query("SELECT id, customer_name, item, quantity, total, status FROM orders")
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	defer rows.Close()

	orders := []Order{}
	for rows.Next() {
		var o Order
		if err := rows.Scan(&o.ID, &o.CustomerName, &o.Item, &o.Quantity, &o.Total, &o.Status); err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
		orders = append(orders, o)
	}
	writeJSON(w, http.StatusOK, orders)
}

func getOrderHandler(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid id"})
		return
	}

	var o Order
	err = db.QueryRow(
		"SELECT id, customer_name, item, quantity, total, status FROM orders WHERE id = ?", id,
	).Scan(&o.ID, &o.CustomerName, &o.Item, &o.Quantity, &o.Total, &o.Status)

	if err == sql.ErrNoRows {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "order not found"})
		return
	}
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, o)
}

func updateOrderHandler(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid id"})
		return
	}

	var o Order
	if err := json.NewDecoder(r.Body).Decode(&o); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON"})
		return
	}
	if o.Status == "" {
		o.Status = "pending"
	}

	res, err := db.Exec(
		"UPDATE orders SET customer_name = ?, item = ?, quantity = ?, total = ?, status = ? WHERE id = ?",
		o.CustomerName, o.Item, o.Quantity, o.Total, o.Status, id,
	)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "order not found"})
		return
	}
	o.ID = id
	writeJSON(w, http.StatusOK, o)
}

func deleteOrderHandler(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid id"})
		return
	}

	res, err := db.Exec("DELETE FROM orders WHERE id = ?", id)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "order not found"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"deleted": true, "id": id})
}

func main() {
	dbPath = os.Getenv("DB_PATH")
	if dbPath == "" {
		dbPath = "/data/orders.db"
	}
	port := os.Getenv("PORT")
	if port == "" {
		port = "8002"
	}

	initDB()
	defer db.Close()

	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", healthHandler)
	mux.HandleFunc("POST /orders", createOrderHandler)
	mux.HandleFunc("GET /orders", listOrdersHandler)
	mux.HandleFunc("GET /orders/{id}", getOrderHandler)
	mux.HandleFunc("PUT /orders/{id}", updateOrderHandler)
	mux.HandleFunc("DELETE /orders/{id}", deleteOrderHandler)

	log.Printf("orders-api listening on :%s (DB: %s)", port, dbPath)
	log.Fatal(http.ListenAndServe(":"+port, mux))
}
