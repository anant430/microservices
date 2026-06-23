package model

import "time"

type TrafficEvent struct {
	SourceIP   string    `json:"source_ip" bson:"source_ip"`
	DestIP     string    `json:"dest_ip" bson:"dest_ip"`
	URL        string    `json:"url,omitempty" bson:"url,omitempty"`
	Method     string    `json:"method,omitempty" bson:"method,omitempty"`
	StatusCode int       `json:"status_code,omitempty" bson:"status_code,omitempty"`
	Timestamp  time.Time `json:"timestamp" bson:"timestamp"`
}
