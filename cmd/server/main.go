package main

import (
	"log"
	"net/http"
	"os"
	"time"

	"github.com/Taher13/charging-session-svc/internal/api"
	"github.com/Taher13/charging-session-svc/internal/store"
)

func main() {
	addr := getenv("ADDR", ":8081")
	srv := &api.Server{Store: store.New(nil), LogDir: getenv("LOG_DIR", "var/logs")}
	httpServer := &http.Server{Addr: addr, Handler: srv.Routes(), ReadHeaderTimeout: 5 * time.Second}
	log.Printf("charging-session-svc listening on %s", addr)
	log.Fatal(httpServer.ListenAndServe())
}

func getenv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
