package handler

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/gorilla/mux"

	"github.com/Anant430/microservices/internal/db"
	"github.com/Anant430/microservices/internal/model"
)

// Handler holds shared resources (e.g., DB client)
type Handler struct {
	DB db.MongoStore
}

// RegisterRoutes sets up all HTTP routes
func RegisterRoutes(r *mux.Router, h *Handler) {
	r.HandleFunc("/insert", h.InsertTrafficLog).Methods("POST")
	r.HandleFunc("/query", h.QueryTrafficLogs).Methods("GET")
	r.HandleFunc("/dependencies", h.GetDependencies).Methods("GET")
}

// InsertTrafficLog handles POST /insert
func (h *Handler) InsertTrafficLog(w http.ResponseWriter, r *http.Request) {
	ctx := context.Background()
	var entry model.TrafficLog

	if err := json.NewDecoder(r.Body).Decode(&entry); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}
	entry.Timestamp = time.Now()

	// Insert log entry
	if err := h.DB.InsertTrafficLog(ctx, entry); err != nil {
		http.Error(w, "DB insert error", http.StatusInternalServerError)
		return
	}

	// Extract and update dependency
	domain := extractDomain(entry.URL)
	if domain != "" {
		if err := h.DB.UpdateDependency(ctx, domain, entry.StatusCode); err != nil {
			log.Printf("Dependency update failed: %v", err)
		}
	}

	w.WriteHeader(http.StatusCreated)
	w.Write([]byte(`{"status":"ok"}`))
}

// QueryTrafficLogs handles GET /query?url=http://example.com
func (h *Handler) QueryTrafficLogs(w http.ResponseWriter, r *http.Request) {
	ctx := context.Background()
	url := r.URL.Query().Get("url")

	logs, err := h.DB.QueryTrafficLogs(ctx, url)
	if err != nil {
		http.Error(w, "Query error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(logs)
}

// GetDependencies handles GET /dependencies
func (h *Handler) GetDependencies(w http.ResponseWriter, r *http.Request) {
	ctx := context.Background()

	deps, err := h.DB.GetAllDependencies(ctx)
	if err != nil {
		http.Error(w, "DB error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(deps)
}

// extractDomain parses domain from a URL (simplified)
func extractDomain(rawURL string) string {
	if strings.HasPrefix(rawURL, "http") {
		parts := strings.Split(rawURL, "//")
		if len(parts) > 1 {
			host := strings.Split(parts[1], "/")[0]
			return host
		}
	}
	return ""
}
