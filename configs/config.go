package configs

import (
    "os"
)

func GetMongoURL() string {
    url := os.Getenv("MONGODB_URI")
    if url == "" {
        return "mongodb://localhost:27017"
    }
    return url
}
