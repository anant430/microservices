package model

import "time"

// TrafficLog represents a single HTTP/HTTPS traffic event.
type TrafficLog struct {
    SourceIP   string    `json:"source_ip" bson:"source_ip"`
    DestIP     string    `json:"dest_ip" bson:"dest_ip"`
    URL        string    `json:"url,omitempty" bson:"url,omitempty"`
    Method     string    `json:"method,omitempty" bson:"method,omitempty"`
    StatusCode int       `json:"status_code,omitempty" bson:"status_code,omitempty"`
    Timestamp  time.Time `json:"timestamp" bson:"timestamp"`
}

// UniqueDependency represents a third-party service seen in traffic.
type UniqueDependency struct {
    Domain        string    `json:"domain" bson:"domain"`
    FirstSeen     time.Time `json:"first_seen" bson:"first_seen"`
    LastSeen      time.Time `json:"last_seen" bson:"last_seen"`
    RequestCount  int       `json:"request_count" bson:"request_count"`
    StatusSamples []int     `json:"status_samples" bson:"status_samples"` // Recent response codes
}

// ServiceHealth (optional/future) could track the uptime/performance of key dependencies
type ServiceHealth struct {
    Domain     string    `json:"domain" bson:"domain"`
    IsHealthy  bool      `json:"is_healthy" bson:"is_healthy"`
    CheckedAt  time.Time `json:"checked_at" bson:"checked_at"`
    ErrorRate  float64   `json:"error_rate" bson:"error_rate"`
}
