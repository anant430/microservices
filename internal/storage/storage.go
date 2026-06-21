package storage

import (
    "encoding/json"
    "os"
)

type PacketInfo struct {
    SourceIP   string `json:"source_ip"`
    DestIP     string `json:"dest_ip"`
    URL        string `json:"url,omitempty"`
    Method     string `json:"method,omitempty"`
    StatusCode int    `json:"status_code,omitempty"`
    SNI        string `json:"sni,omitempty"`
    Timestamp  string `json:"timestamp"`
}

func SaveToJSON(filename string, data PacketInfo) error {
    file, err := os.OpenFile(filename, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
    if err != nil {
        return err
    }
    defer file.Close()

    jsonData, err := json.Marshal(data)
    if err != nil {
        return err
    }

    _, err = file.Write(append(jsonData, '\n'))
    return err
}
