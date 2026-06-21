package model

type PacketEvent struct {
	SourceIP   string `json:"source_ip"`
	DestIP     string `json:"dest_ip"`
	URL        string `json:"url,omitempty"`
	Method     string `json:"method,omitempty"`
	StatusCode int    `json:"status_code,omitempty"`
	Timestamp  string `json:"timestamp"`
}
