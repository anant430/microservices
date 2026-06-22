package model

import "time"

type TrafficLog struct {
    SourceIP    string    `bson:"source_ip"`
    DestIP      string    `bson:"dest_ip"`
    URL         string    `bson:"url"`
    Method      string    `bson:"method"`
    StatusCode  int       `bson:"status_code"`
    Timestamp   time.Time `bson:"timestamp"`
}
