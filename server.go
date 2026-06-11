package main

import (
	"crypto/subtle"
	"embed"
	"encoding/json"
	"fmt"
	"io/fs"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

//go:embed ui/*
var uiFiles embed.FS

var (
	server      *http.Server
	mu          sync.Mutex
	httpUser    string
	httpPass    string
	httpBind    string
	httpPort    int
)

type Status struct {
	Status      string       `json:"status"`
	Uptime      string       `json:"uptime"`
	Version     string       `json:"version"`
	StartTime   time.Time    `json:"start_time"`
	ConfigCount int          `json:"config_count"`
	Backups     []BackupInfo `json:"backups,omitempty"`
	UIURL       string       `json:"ui_url"`
	AuthEnabled bool         `json:"auth_enabled"`
}

type BackupInfo struct {
	Name        string `json:"name"`
	Source      string `json:"source"`
	Dest        string `json:"dest"`
	Retention   int    `json:"retention"`
	Enabled     bool   `json:"enabled"`
	PasswordSet bool   `json:"password_set"`
}

type ArchiveInfo struct {
	Name      string `json:"name"`
	Path      string `json:"path"`
	Size      int64  `json:"size"`
	Timestamp string `json:"timestamp"`
	SHA       string `json:"sha"`
}

var serverStatus Status
var startTime time.Time

// basicAuth wraps a handler with HTTP Basic Auth when credentials are set.
func basicAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if httpUser == "" {
			next.ServeHTTP(w, r)
			return
		}
		user, pass, ok := r.BasicAuth()
		if !ok || subtle.ConstantTimeCompare([]byte(user), []byte(httpUser)) != 1 ||
			subtle.ConstantTimeCompare([]byte(pass), []byte(httpPass)) != 1 {
			w.Header().Set("WWW-Authenticate", `Basic realm="gob-cli"`)
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func startServer(port int) {
	startTime = time.Now()
	httpPort = port
	httpBind = os.Getenv("GOB_CLI_BIND")
	if httpBind == "" {
		httpBind = "127.0.0.1"
	}
	httpUser = os.Getenv("GOB_CLI_USER")
	httpPass = os.Getenv("GOB_CLI_PASSWORD")

	serverStatus = Status{
		Status:      "running",
		Version:     Version,
		StartTime:   startTime,
		AuthEnabled: httpUser != "",
	}

	// Load config for initial status
	refreshStatus()

	// Start the scheduler
	globalScheduler.Start()

	mux := http.NewServeMux()

	// API endpoints
	mux.HandleFunc("/api/status", handleStatusAPI)
	mux.HandleFunc("/api/health", handleHealthAPI)
	mux.HandleFunc("/api/backups/", handleBackupsAPI)
	mux.HandleFunc("/api/backups", handleBackupsListAPI)

	// Serve UI
	uiSub, _ := fs.Sub(uiFiles, "ui")
	fileServer := http.FileServer(http.FS(uiSub))
	mux.Handle("/", fileServer)

	addr := fmt.Sprintf("%s:%d", httpBind, port)

	serverStatus.UIURL = fmt.Sprintf("http://%s:%d", httpBind, port)
	if httpBind == "0.0.0.0" {
		serverStatus.UIURL = fmt.Sprintf("http://<your-ip>:%d", port)
	}

	server = &http.Server{
		Addr:    addr,
		Handler: rateLimitMiddleware(basicAuth(mux)),
	}

	log.Printf("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")
	log.Printf("  gob-cli UI: %s", serverStatus.UIURL)
	if httpUser != "" {
		log.Printf("  Auth:      basic (%s / ****)", httpUser)
	} else {
		log.Printf("  Auth:      none (UNAUTHENTICATED)")
	}
	log.Printf("  Backups:   %d configured", serverStatus.ConfigCount)
	log.Printf("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")

	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("Server error: %v", err)
	}
}

// refreshStatus reloads config into serverStatus.
func refreshStatus() {
	mu.Lock()
	defer mu.Unlock()

	serverStatus.Uptime = time.Since(startTime).String()
	serverStatus.UIURL = fmt.Sprintf("http://%s:%d", httpBind, httpPort)
	if httpBind == "0.0.0.0" {
		serverStatus.UIURL = fmt.Sprintf("http://<your-ip>:%d", httpPort)
	}

	if cfg, err := LoadConfig(); err == nil {
		serverStatus.ConfigCount = len(cfg.Backups)
		serverStatus.Backups = nil
		for _, b := range cfg.Backups {
			serverStatus.Backups = append(serverStatus.Backups, BackupInfo{
				Name:        b.Name,
				Source:      b.Source,
				Dest:        b.Dest,
				Retention:   b.Retention,
				Enabled:     b.Enabled,
				PasswordSet: b.Password != "" || masterPassword != "",
			})
		}
	}
}

// handleStatusAPI returns the server status as JSON.
func handleStatusAPI(w http.ResponseWriter, r *http.Request) {
	refreshStatus()
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(serverStatus)
}

// handleHealthAPI returns a simple health check.
func handleHealthAPI(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"status":  "healthy",
		"version": Version,
	})
}

// handleBackupsListAPI lists all configured backups with their archive files.
func handleBackupsListAPI(w http.ResponseWriter, r *http.Request) {
	cfg, err := LoadConfig()
	if err != nil {
		jsonErr(w, 500, "load config: "+err.Error())
		return
	}

	type backupEntry struct {
		BackupInfo
		Archives []ArchiveInfo `json:"archives"`
	}

	var result []backupEntry
	for _, b := range cfg.Backups {
		dest := b.Dest
		if dest == "" {
			dest = filepath.Join(defaultBackupDir(), b.Name)
		}
		archives := listArchivesInDir(dest)
		result = append(result, backupEntry{
			BackupInfo: BackupInfo{
				Name:        b.Name,
				Source:      b.Source,
				Dest:        dest,
				Retention:   b.Retention,
				Enabled:     b.Enabled,
				PasswordSet: b.Password != "" || masterPassword != "",
			},
			Archives: archives,
		})
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
}

// handleBackupsAPI handles /api/backups/{name} and /api/backups/{name}/{file}.
func handleBackupsAPI(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/api/backups/")
	parts := strings.SplitN(path, "/", 2)

	if len(parts) == 0 || parts[0] == "" {
		jsonErr(w, 400, "missing backup name")
		return
	}

	backupName := parts[0]
	remaining := ""
	if len(parts) > 1 {
		remaining = parts[1]
	}

	// Find the backup config
	cfg, err := LoadConfig()
	if err != nil {
		jsonErr(w, 500, "load config: "+err.Error())
		return
	}

	var match *BackupConfig
	for _, b := range cfg.Backups {
		if b.Name == backupName {
			match = &b
			break
		}
	}
	if match == nil {
		jsonErr(w, 404, "backup not found: "+backupName)
		return
	}

	dest := match.Dest
	if dest == "" {
		dest = filepath.Join(defaultBackupDir(), match.Name)
	}

	if remaining == "" {
		// List archives for this backup
		archives := listArchivesInDir(dest)
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(archives)
		return
	}

	// Download a specific archive
	zipPath := filepath.Join(dest, remaining)
	// Prevent path traversal
	if !strings.HasPrefix(filepath.Clean(zipPath), filepath.Clean(dest)+string(filepath.Separator)) &&
		filepath.Clean(zipPath) != filepath.Clean(dest) {
		jsonErr(w, 403, "forbidden")
		return
	}

	if _, err := os.Stat(zipPath); os.IsNotExist(err) {
		jsonErr(w, 404, "archive not found")
		return
	}

	w.Header().Set("Content-Type", "application/zip")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, filepath.Base(zipPath)))
	http.ServeFile(w, r, zipPath)
}

// listArchivesInDir returns all .zip files in a directory with their metadata.
func listArchivesInDir(dir string) []ArchiveInfo {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}

	var archives []ArchiveInfo
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".zip") {
			continue
		}
		info, err := e.Info()
		if err != nil {
			continue
		}

		// Parse name: {name}_{timestamp}_{sha[:16]}.zip
		sha := ""
		ts := ""
		name := strings.TrimSuffix(e.Name(), ".zip")
		parts := strings.Split(name, "_")
		if len(parts) >= 3 {
			sha = parts[len(parts)-1]
			// Timestamp is between name and sha
			ts = strings.Join(parts[1:len(parts)-1], "_")
		}

		archives = append(archives, ArchiveInfo{
			Name:      e.Name(),
			Path:      e.Name(),
			Size:      info.Size(),
			Timestamp: ts,
			SHA:       sha,
		})
	}

	// Sort newest first (reverse alphabetical = newest zip name sorts later)
	for i := 0; i < len(archives)-1; i++ {
		for j := i + 1; j < len(archives); j++ {
			if archives[i].Name < archives[j].Name {
				archives[i], archives[j] = archives[j], archives[i]
			}
		}
	}

	return archives
}

// jsonErr writes a JSON error response.
func jsonErr(w http.ResponseWriter, code int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(map[string]string{"error": msg})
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
