package parser

import (
    "bytes"
    "encoding/binary"
    "fmt"
)

func ParseTLS(data []byte, srcIP, dstIP string) {
    if len(data) < 5 || data[0] != 0x16 {
        return
    }

    session := bytes.NewReader(data[5:])
    var version uint16
    var length uint16

    binary.Read(session, binary.BigEndian, &version)
    binary.Read(session, binary.BigEndian, &length)

    session.Seek(34, 1)

    var sniLen uint16
    binary.Read(session, binary.BigEndian, &sniLen)

    sni := make([]byte, sniLen)
    session.Read(sni)

    fmt.Printf("[TLS] %s -> %s | SNI: %s\n", srcIP, dstIP, string(sni))
}
