package main

import (
 "log"
 "os"
 "time"
)

var store *CatalogStore

func init() {
 store = NewCatalogStore()
}

func LogActivity(format string, args ...interface{}) {
 f, err := os.OpenFile("app_activity.log", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
 if err != nil {
  log.Printf("не удалось открыть лог: %v", err)
  return
 }
 defer f.Close()
 msg := time.Now().Format("2006-01-02 15:04:05") + " " + format + "\n"
 _, _ = f.WriteString(msg)
}
