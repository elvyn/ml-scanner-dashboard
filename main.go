package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"

	"ml-agent-dashboard/api"
	"ml-agent-dashboard/db"
)

var (
	Version   = "dev"
	BuildTime = "unknown"
)

func main() {
	port := flag.Int("port", 8080, "Server port")
	dbPath := flag.String("db", "dashboard.db", "SQLite database path")
	showVersion := flag.Bool("version", false, "Show version and exit")
	flag.Parse()

	if *showVersion {
		fmt.Printf("ml-agent-dashboard %s (built %s)\n", Version, BuildTime)
		os.Exit(0)
	}

	if err := db.Init(*dbPath); err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer db.Close()

	exe, _ := os.Executable()
	staticDir := filepath.Join(filepath.Dir(exe), "web")
	if _, err := os.Stat(staticDir); os.IsNotExist(err) {
		staticDir = "web"
	}

	router := api.NewRouter(staticDir)

	addr := fmt.Sprintf(":%d", *port)
	log.Printf("ML Agent Dashboard %s", Version)
	log.Printf("Server starting on http://localhost%s", addr)
	log.Printf("Database: %s", *dbPath)
	log.Printf("Static files: %s", staticDir)

	if err := http.ListenAndServe(addr, router); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}
