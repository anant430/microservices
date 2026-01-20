package parser

import (
    "bufio"
    "bytes"
    "fmt"
    "strings"
)

func ParseHTTP(data []byte, srcIP, dstIP string) {
    reader := bufio.NewReader(bytes.NewReader(data))
    line, _, err := reader.ReadLine()
    if err != nil {
        return
    }

    parts := strings.Split(string(line), " ")
    if len(parts) < 2 {
        return
    }

    methodOrVersion := parts[0]
    urlOrCode := parts[1]

    method := ""
    statusCode := 0
    url := ""

    if strings.HasPrefix(methodOrVersion, "HTTP/") {
        fmt.Sscanf(urlOrCode, "%d", &statusCode)
    } else {
        method = methodOrVersion
        url = urlOrCode
    }

    fmt.Printf("[HTTP] %s -> %s | Method: %s | URL: %s | Status: %d\n",
        srcIP, dstIP, method, url, statusCode)
}
