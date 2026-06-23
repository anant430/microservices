package model

import "time"

type Dependency struct {
    Domain         string    `json:"domain" bson:"domain"`
    FirstSeen      time.Time `json:"first_seen" bson:"first_seen"`
    LastSeen       time.Time `json:"last_seen" bson:"last_seen"`
    TotalRequests  int       `json:"total_requests" bson:"total_requests"`
    StatusCodes    []int     `json:"status_codes" bson:"status_codes"`
}
