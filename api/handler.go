package api

import (
    "encoding/json"
    "net/http"
    "time"

    "go.mongodb.org/mongo-driver/bson"

    "github.com/Anant430/microservices/internal/model"
    "github.com/Anant430/microservices/internal/storage"
)

func InsertLogHandler(w http.ResponseWriter, r *http.Request) {
    var log model.TrafficLog
    if err := json.NewDecoder(r.Body).Decode(&log); err != nil {
        http.Error(w, err.Error(), http.StatusBadRequest)
        return
    }
    log.Timestamp = time.Now()
    if err := storage.InsertTrafficLog(log); err != nil {
        http.Error(w, err.Error(), http.StatusInternalServerError)
        return
    }
    w.WriteHeader(http.StatusCreated)
}

func QueryLogsHandler(w http.ResponseWriter, r *http.Request) {
    url := r.URL.Query().Get("url")
    status := r.URL.Query().Get("status")

    filter := bson.M{}
    if url != "" {
        filter["url"] = url
    }
    if status != "" {
        filter["status_code"] = status
    }

    logs, err := storage.QueryLogs(filter)
    if err != nil {
        http.Error(w, err.Error(), http.StatusInternalServerError)
        return
    }

    json.NewEncoder(w).Encode(logs)
}

func MongoHealthCheck(w http.ResponseWriter, r *http.Request) {
    err := storage.DB.Client().Ping(r.Context(), nil)
    if err != nil {
        http.Error(w, "MongoDB not healthy", http.StatusServiceUnavailable)
    } else {
        w.WriteHeader(http.StatusOK)
        w.Write([]byte("MongoDB is healthy"))
    }
}
