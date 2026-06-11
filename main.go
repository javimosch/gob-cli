package main

import (
	"flag"
	"fmt"
	"os"
)

const Version = "0.2.0"

func main() {
	if len(os.Args) < 2 {
		printHelp()
		os.Exit(1)
	}

	command := os.Args[1]

	switch command {
	case "start":
		handleStart()
	case "stop":
		handleStop()
	case "status":
		handleStatus()
	case "version":
		handleVersion()
	case "help", "--help", "-h":
		printHelp()
	default:
		fmt.Fprintf(os.Stderr, "Unknown command: %s\n", command)
		printHelp()
		os.Exit(1)
	}
}

func handleStart() {
	startCmd := flag.NewFlagSet("start", flag.ExitOnError)
	port := startCmd.Int("port", 0, "Port for HTTP status server (0 = disabled)")
	daemon := startCmd.Bool("daemon", false, "Run as daemon in background")
	password := startCmd.String("password", "", "Master password for zip encryption (overrides env/config)")
	bind := startCmd.String("bind", "", "Bind address (default 127.0.0.1, use 0.0.0.0 for all interfaces)")
	user := startCmd.String("user", "", "Basic auth username for the UI")
	rateLimit := startCmd.Int("rate-limit", 30, "Max requests per minute per IP (0 = unlimited)")
	startCmd.Parse(os.Args[2:])

	if *password != "" {
		masterPassword = *password
	}
	if pw := os.Getenv("GOB_CLI_PASSWORD"); pw != "" && masterPassword == "" {
		masterPassword = pw
	}

	// Apply env overrides for bind/user if not set via flags
	if *bind != "" {
		os.Setenv("GOB_CLI_BIND", *bind)
	}
	if *user != "" {
		os.Setenv("GOB_CLI_USER", *user)
	}
	if envUser := os.Getenv("GOB_CLI_USER"); envUser != "" {
		os.Setenv("GOB_CLI_USER", envUser)
	}

	if *rateLimit > 0 {
		globalRateLimiter.setLimit(*rateLimit)
	}
	// Env override for daemon child process
	if rl := os.Getenv("GOBCLI_RATE_LIMIT"); rl != "" {
		var n int
		if _, err := fmt.Sscanf(rl, "%d", &n); err == nil && n > 0 {
			globalRateLimiter.setLimit(n)
		}
	}
	// Persist to env for daemon child
	os.Setenv("GOBCLI_RATE_LIMIT", fmt.Sprintf("%d", *rateLimit))

	if *daemon {
		startDaemon(*port)
	} else {
		startServer(*port)
	}
}

func handleStop() {
	stopDaemon()
}

func handleStatus() {
	checkDaemonStatus()
}

func handleVersion() {
	fmt.Printf("gob-cli v%s\n", Version)
}

func printHelp() {
	fmt.Println("gob-cli - Go Backups: scheduled rsync + encrypted zip archiver")
	fmt.Println()
	fmt.Println("Usage:")
	fmt.Println("  gob-cli <command> [options]")
	fmt.Println()
	fmt.Println("Commands:")
	fmt.Println("  start       Start backup daemon")
	fmt.Println("  stop        Stop daemon")
	fmt.Println("  status      Check daemon status")
	fmt.Println("  version     Show version")
	fmt.Println("  help        Show this help")
	fmt.Println()
	fmt.Println("Start Options:")
	fmt.Println("  -port int       HTTP server port (default 0 = disabled)")
	fmt.Println("  -bind addr      Bind address (default 127.0.0.1, use 0.0.0.0 for all)")
	fmt.Println("  -daemon         Run as daemon in background")
	fmt.Println("  -password str   Master password for zip encryption")
	fmt.Println("  -user str       Basic auth username for UI")
	fmt.Println("  -rate-limit n   Max requests/min per IP (default 30, 0 = unlimited)")
	fmt.Println()
	fmt.Println("Environment:")
	fmt.Println("  GOB_CLI_PASSWORD   Master password for zip encryption")
	fmt.Println("  GOB_CLI_BIND       Bind address (overrides --bind)")
	fmt.Println("  GOB_CLI_USER       Basic auth username")
	fmt.Println()
	fmt.Println("Config:")
	fmt.Println("  ~/.config/gob-cli/config.json   JSON backup definitions")
	fmt.Println()
	fmt.Println("Rate Limiting:")
	fmt.Println("  Enabled by default at 30 req/min per IP (sliding window).")
	fmt.Println("  Set --rate-limit 0 to disable, or --rate-limit N to adjust.")
	fmt.Println("  Respects X-Forwarded-For / X-Real-IP headers behind proxies.")
	fmt.Println()
	fmt.Println("UI Endpoints (when -port is set):")
	fmt.Println("  GET /                          Web UI to browse/download backups")
	fmt.Println("  GET /api/backups               List all backups + archives")
	fmt.Println("  GET /api/backups/{name}        List archives for a backup")
	fmt.Println("  GET /api/backups/{name}/{file}  Download an archive")
	fmt.Println()
	fmt.Println("Examples:")
	fmt.Println("  gob-cli start")
	fmt.Println("  gob-cli start -port 8080")
	fmt.Println("  gob-cli start -port 8080 -bind 0.0.0.0")
	fmt.Println("  gob-cli start -port 8080 -user admin")
	fmt.Println("  gob-cli start -daemon -port 8080 -user admin")
	fmt.Println("  gob-cli start -daemon -password 'mysecret'")
	fmt.Println("  gob-cli start -rate-limit 10")
	fmt.Println("  gob-cli stop")
	fmt.Println("  gob-cli status")
}
