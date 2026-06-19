package main

import (
    "flag"
    "log"
    "time"

    "github.com/Anant430/microservices/internal/sniffer"
)

func main() {
    iface := flag.String("iface", "eth0", "Network interface to capture from")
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
    if err := sniffer.StartCapture(cfg); err != nil {
        log.Fatalf("Sniffer error: %v", err)
    }
}
