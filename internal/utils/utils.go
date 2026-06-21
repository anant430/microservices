package utils

import "time"

func CurrentTimestamp() string {
    return time.Now().Format(time.RFC3339)
}
