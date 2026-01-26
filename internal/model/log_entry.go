package model

import "time"

type LogEntry struct {
    SourceIP   string    `json:"source_ip" bson:"source_ip"`
    DestIP     string    `json:"dest_ip" bson:"dest_ip"`
    URL        string    `json:"url" bson:"url"`
    Method     string    `json:"method" bson:"method"`
    StatusCode int       `json:"status_code" bson:"status_code"`
    Timestamp  time.Time `json:"timestamp" bson:"timestamp"`
}
