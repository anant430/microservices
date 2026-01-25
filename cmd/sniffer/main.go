package main

import (
	"flag"
	"github.com/Anant430/microservices/api"
	"github.com/Anant430/microservices/configs"
	"github.com/Anant430/microservices/internal/capture"
	"github.com/Anant430/microservices/internal/storage"
	"log"
	"net/http"
	"time"
)

func main() {
	iface := flag.String("iface", "", "Network interface to capture from")
	ports := flag.String("ports", "80 or 443", "Port filter in BPF syntax (e.g., '80 or 443 or 8080')")
	snaplen := flag.Int("snaplen", 1600, "Snap length for packet capture")
	timeout := flag.Int("timeout", 30, "Timeout in seconds")

	flag.Parse()

	cfg := sniffer.SnifferConfig{
		Interface:  *iface,
		PortFilter: *ports,
		SnapLen:    int32(*snaplen),
		Timeout:    time.Duration(*timeout) * time.Second,
	}

	log.Println("Starting sniffer...")
	go func() {
		if err := sniffer.StartCapture(cfg); err != nil {
			log.Fatalf("Sniffer error: %v", err)
		}
	}()

	mongoURI := configs.GetMongoURL()
	storage.InitMongo(mongoURI)

	http.HandleFunc("/insert", api.InsertLogHandler)
	http.HandleFunc("/query", api.QueryLogsHandler)
	http.HandleFunc("/healthz", api.MongoHealthCheck)

	log.Println("Server started at :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))

}
