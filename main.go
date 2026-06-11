package main

import (
	"flag"
	"fmt"
	"os"
)

const Version = "0.1.0"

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
	startCmd.Parse(os.Args[2:])

	if *password != "" {
		masterPassword = *password
	}

	if pw := os.Getenv("GOB_CLI_PASSWORD"); pw != "" && masterPassword == "" {
		masterPassword = pw
	}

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
	fmt.Println("  -port int       HTTP status server port (0 = disabled, default 0)")
	fmt.Println("  -daemon         Run as daemon in background")
	fmt.Println("  -password str   Master password for zip encryption")
	fmt.Println()
	fmt.Println("Environment:")
	fmt.Println("  GOB_CLI_PASSWORD   Master password for zip encryption")
	fmt.Println()
	fmt.Println("Config:")
	fmt.Println("  ~/.config/gob-cli/config.json   JSON backup definitions")
	fmt.Println()
	fmt.Println("Examples:")
	fmt.Println("  gob-cli start")
	fmt.Println("  gob-cli start -daemon")
	fmt.Println("  gob-cli start -daemon -password 'mysecret'")
	fmt.Println("  gob-cli stop")
	fmt.Println("  gob-cli status")
}
