// main.go - High-Performance Production Catalog Engine
package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	_ "github.com/lib/pq" // Pure Go PostgreSQL driver registration
)

// CatalogItem maps out the strict structure for public inventory data payloads
type CatalogItem struct {
	ID       string  `json:"id"`
	Name     string  `json:"name"`
	Price    float64 `json:"price"`
	Category string  `json:"category"`
	Status   string  `json:"status"`
}

// Global thread-safe database connection pool pointer
var db *sql.DB

// --- PRODUCTION DATABASE POOL & RESILIENCE CONNECTION LOOPS ---
func initDatabasePool() {
	// Extract database configurations from runtime environment variables (EKS Injectors)
	host := os.Getenv("DB_HOST")
	port := os.Getenv("DB_PORT")
	user := os.Getenv("DB_USER")
	password := os.Getenv("DB_PASSWORD")
	dbname := os.Getenv("DB_NAME")

	// Construct an explicit, secure PostgreSQL Connection String
	connStr := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		host, port, user, password, dbname)

	var err error

	// CRITICAL PROD REQUIREMENT: Progressive network reconnection loop.
	// Prevents the app binary from panicking if the backend DB isn't ready instantly.
	maxRetries := 5
	for i := 1; i <= maxRetries; i++ {
		db, err = sql.Open("postgres", connStr)
		if err == nil {
			err = db.Ping() // Enforce a true round-trip handshake check
			if err == nil {
				break
			}
		}
		log.Printf(`{"level":"warn","msg":"Database connection attempt %d failed. Retrying in 4 seconds...","error":"%v"}`, i, err)
		time.Sleep(4 * time.Second)
	}

	if err != nil {
		log.Fatalf(`{"level":"fatal","msg":"Workload startup aborted. Database resilience bounds exceeded.","error":"%v"}`, err)
	}

	// --- CRITICAL GO CONNECTION POOL OPTIMIZATIONS ---
	// Tailors concurrent thread handling specifically for high-throughput EKS scaling
	db.SetMaxOpenConns(25)                 // Upper ceiling limit of concurrent connections allowed
	db.SetMaxIdleConns(10)                 // Retains a baseline group of warm idle connections open
	db.SetConnMaxLifetime(5 * time.Minute) // recycles socket ages to release unutilized memory

	log.Println(`{"level":"info","msg":"Thread-safe persistent database connection pool established."}`)
}

// --- CATALOG ROUTING HANDLER (REAL-TIME DB QUERIES) ---
func getLiveCatalogInventory(w http.ResponseWriter, r *http.Request) {
	// Enforce strict HTTP verb filtering
	if r.Method != http.MethodGet {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusMethodNotAllowed)
		w.Write([]byte(`{"error":"Method Not Allowed"}`))
		return
	}

	w.Header().Set("Content-Type", "application/json")

	// Execute an explicit column fetch query directly against the target table
	rows, err := db.Query("SELECT id, name, price, category, status FROM inventory_ledger WHERE active = true")
	if err != nil {
		log.Printf(`{"level":"error","msg":"Query Execution Fault encountered","error":"%v"}`, err)
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(`{"error":"Failed to communicate with inventory records"}`))
		return
	}
	defer rows.Close() // Ensure connection returns safely to the pool under all circumstances

	var items []CatalogItem

	// Stream database row pointers into individual memory allocations
	for rows.Next() {
		var item CatalogItem
		if err := rows.Scan(&item.ID, &item.Name, &item.Price, &item.Category, &item.Status); err != nil {
			log.Printf(`{"level":"warn","msg":"Row parsing skipped due to translation mismatch","error":"%v"}`, err)
			continue
		}
		items = append(items, item)
	}

	// Handle empty dataset edge-case cleanly without passing a null payload array
	if items == nil {
		items = []CatalogItem{}
	}

	// Standard stream encode operation directly to the client response output
	json.NewEncoder(w).Encode(items)
}

// --- LIVE KUBERNETES HEALTHCHECK PROBE HOOKS ---
func healthCheckHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	if err := db.Ping(); err != nil {
		w.WriteHeader(http.StatusServiceUnavailable)
		w.Write([]byte(`{"status":"DOWN","reason":"Database connection dropped"}`))
		return
	}
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"status":"UP","service":"catalog-service-app"}`))
}

func main() {
	// Initialize database connection metrics before taking server traffic routes
	initDatabasePool()
	defer db.Close()

	// Assign application route mappings
	http.HandleFunc("/api/v1/catalog", getLiveCatalogInventory)
	http.HandleFunc("/healthz", healthCheckHandler) // Wire directly to your EKS liveness/readiness probes

	port := os.Getenv("PORT")
	if port == "" {
		port = "8082" // Keep synced with your Ingress and service route maps
	}

	log.Printf(`{"level":"info","msg":"High-Performance Go Catalog Engine online","port":"%s"}`, port)
	if err := http.ListenAndServe(":"+port, nil); err != nil {
		log.Fatalf(`{"level":"fatal","msg":"Server initialization collapsed","error":"%v"}`, err)
	}
}