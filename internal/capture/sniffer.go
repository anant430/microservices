package sniffer

import (
    "fmt"
    "log"
    "time"

    "github.com/google/gopacket"
    "github.com/google/gopacket/pcap"
)

type SnifferConfig struct {
    Interface  string
    PortFilter string // e.g. "80 or 443"
    SnapLen    int32
    Timeout    time.Duration
}

func StartCapture(cfg SnifferConfig) error {
    handle, err := pcap.OpenLive(cfg.Interface, cfg.SnapLen, true, cfg.Timeout)
    if err != nil {
        return fmt.Errorf("error opening device %s: %v", cfg.Interface, err)
    }
    defer handle.Close()

    filter := fmt.Sprintf("tcp and port (%s)", cfg.PortFilter)
    if err := handle.SetBPFFilter(filter); err != nil {
        return fmt.Errorf("error setting BPF filter: %v", err)
    }
    log.Printf("Listening on %s with filter: %s", cfg.Interface, filter)

    packetSource := gopacket.NewPacketSource(handle, handle.LinkType())
    for packet := range packetSource.Packets() {
        processPacket(packet)
    }

    return nil
}

func processPacket(packet gopacket.Packet) {
    netLayer := packet.NetworkLayer()
    transLayer := packet.TransportLayer()

    if netLayer == nil || transLayer == nil {
        return
    }

    src, dst := netLayer.NetworkFlow().Endpoints()
    srcPort, dstPort := transLayer.TransportFlow().Endpoints()

    log.Printf("[PACKET] %s:%s -> %s:%s (%s)",
        src, srcPort, dst, dstPort, transLayer.LayerType())
}
