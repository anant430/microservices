package parser

import (
    "github.com/google/gopacket"
    "github.com/google/gopacket/layers"
)

func ParsePacket(packet gopacket.Packet) {
    tcpLayer := packet.Layer(layers.LayerTypeTCP)
    ipLayer := packet.Layer(layers.LayerTypeIPv4)

    if tcpLayer == nil || ipLayer == nil {
        return
    }

    tcp, _ := tcpLayer.(*layers.TCP)
    ip, _ := ipLayer.(*layers.IPv4)

    data := tcp.Payload
    if len(data) == 0 {
        return
    }

    if tcp.DstPort == 80 || tcp.SrcPort == 80 {
        ParseHTTP(data, ip.SrcIP.String(), ip.DstIP.String())
    } else if tcp.DstPort == 443 || tcp.SrcPort == 443 {
        ParseTLS(data, ip.SrcIP.String(), ip.DstIP.String())
    }
}
