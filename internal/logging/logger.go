package logging

import (
    "log"
    "os"
)

var Logger *log.Logger

func InitLogger(filePath string) error {
    file, err := os.OpenFile(filePath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
    if err != nil {
        return err
    }

    Logger = log.New(file, "", log.LstdFlags|log.Lshortfile)
    return nil
}
