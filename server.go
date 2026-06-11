package main

import (
	"embed"
	"encoding/json"
	"fmt"
	"io/fs"
	"log"
	"net/http"
	"sync"
	"time"
)

//go:embed ui/*
var uiFiles embed.FS

var (
	server *http.Server
	mu     sync.Mutex
)

type Status struct {
	Status      string       `json:"status"`
	Uptime      string       `json:"uptime"`
	Version     string       `json:"version"`
	StartTime   time.Time    `json:"start_time"`
	ConfigCount int          `json:"config_count"`
	Backups     []BackupInfo `json:"backups,omitempty"`
}

type BackupInfo struct {
	Name      string `json:"name"`
	Source    string `json:"source"`
	Dest      string `json:"dest"`
	Retention int    `json:"retention"`
	Enabled   bool   `json:"enabled"`
	PasswordSet bool `json:"password_set"`
}

var serverStatus Status

func startServer(port int) {
	serverStatus = Status{
		Status:    "running",
		Version:   Version,
		StartTime: time.Now(),
	}

	// Load config for initial status
	if cfg, err := LoadConfig(); err == nil {
		serverStatus.ConfigCount = len(cfg.Backups)
		for _, b := range cfg.Backups {
			serverStatus.Backups = append(serverStatus.Backups, BackupInfo{
				Name:      b.Name,
				Source:    b.Source,
				Dest:      b.Dest,
				Retention: b.Retention,
				Enabled:   b.Enabled,
				PasswordSet: b.Password != "" || masterPassword != "",
			})
		}
	}

	// Start the scheduler
	globalScheduler.Start()

	mux := http.NewServeMux()

	// API endpoints
	mux.HandleFunc("/api/status", handleStatusAPI)
	mux.HandleFunc("/api/health", handleHealthAPI)

	if port > 0 {
		// Serve UI only when port is explicitly set
		uiSub, _ := fs.Sub(uiFiles, "ui")
		fileServer := http.FileServer(http.FS(uiSub))
		mux.Handle("/", fileServer)

		server = &http.Server{
			Addr:    fmt.Sprintf(":%d", port),
			Handler: mux,
		}
		log.Printf("Server starting on http://localhost:%d", port)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server error: %v", err)
		}
	} else {
		// No HTTP server — just run the scheduler in foreground
		log.Printf("No HTTP server configured (port=0), running backup scheduler only")
		log.Printf("Press Ctrl+C to stop")
		select {}
	}
}

func handleStatusAPI(w http.ResponseWriter, r *http.Request) {
	mu.Lock()
	defer mu.Unlock()

	serverStatus.Uptime = time.Since(serverStatus.StartTime).String()

	// Refresh config count
	if cfg, err := LoadConfig(); err == nil {
		serverStatus.ConfigCount = len(cfg.Backups)
		serverStatus.Backups = nil
		for _, b := range cfg.Backups {
			serverStatus.Backups = append(serverStatus.Backups, BackupInfo{
				Name:      b.Name,
				Source:    b.Source,
				Dest:      b.Dest,
				Retention: b.Retention,
				Enabled:   b.Enabled,
				PasswordSet: b.Password != "" || masterPassword != "",
			})
		}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(serverStatus)
}

func handleHealthAPI(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"status":  "healthy",
		"version": Version,
	})
}

// contentType returns the MIME type for a file path (used for UI files).
func contentType(path string) string {
	ext := filepathExtension(path)
	switch ext {
	case ".html":
		return "text/html"
	case ".css":
		return "text/css"
	case ".js":
		return "application/javascript"
	case ".json":
		return "application/json"
	case ".svg":
		return "image/svg+xml"
	case ".png":
		return "image/png"
	case ".jpg", ".jpeg":
		return "image/jpeg"
	case ".ico":
		return "image/x-icon"
	default:
		return "application/octet-stream"
	}
}

func filepathExtension(path string) string {
	for i := len(path) - 1; i >= 0; i-- {
		if path[i] == '.' {
			return path[i:]
		}
		if path[i] == '/' {
			break
		}
	}
	return ""
}
