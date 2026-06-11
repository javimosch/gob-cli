package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
)

const (
	pidFile = "/tmp/gob-cli.pid"
	logFile = "/tmp/gob-cli.log"
)

func startDaemon(port int) {
	if isDaemonRunning() {
		fmt.Println("Daemon is already running")
		return
	}

	execPath, err := os.Executable()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error getting executable path: %v\n", err)
		os.Exit(1)
	}

	// Pass through env vars so the forked process inherits them
	env := os.Environ()
	if masterPassword != "" {
		env = append(env, "GOB_CLI_PASSWORD="+masterPassword)
	}
	if u := os.Getenv("GOB_CLI_USER"); u != "" {
		env = append(env, "GOB_CLI_USER="+u)
	}
	if b := os.Getenv("GOB_CLI_BIND"); b != "" {
		env = append(env, "GOB_CLI_BIND="+b)
	}

	args := []string{execPath, "start"}
	if port > 0 {
		args = append(args, fmt.Sprintf("-port=%d", port))
	}
	// Pass rate-limit to child process via env
	if rl := os.Getenv("GOBCLI_RATE_LIMIT"); rl != "" {
		env = append(env, "GOBCLI_RATE_LIMIT="+rl)
	}

	cmd := exec.Command(args[0], args[1:]...)
	cmd.Env = env

	logFileHandle, err := os.OpenFile(logFile, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error opening log file: %v\n", err)
		os.Exit(1)
	}
	defer logFileHandle.Close()

	cmd.Stdout = logFileHandle
	cmd.Stderr = logFileHandle

	if err := cmd.Start(); err != nil {
		fmt.Fprintf(os.Stderr, "Error starting daemon: %v\n", err)
		os.Exit(1)
	}

	pid := cmd.Process.Pid
	if err := os.WriteFile(pidFile, []byte(fmt.Sprintf("%d", pid)), 0644); err != nil {
		fmt.Fprintf(os.Stderr, "Error writing PID file: %v\n", err)
		cmd.Process.Kill()
		os.Exit(1)
	}

	fmt.Printf("Daemon started with PID %d\n", pid)
	fmt.Printf("Logs: %s\n", logFile)
}

func stopDaemon() {
	pidData, err := os.ReadFile(pidFile)
	if err != nil {
		if os.IsNotExist(err) {
			fmt.Println("Daemon is not running")
			return
		}
		fmt.Fprintf(os.Stderr, "Error reading PID file: %v\n", err)
		os.Exit(1)
	}

	var pid int
	fmt.Sscanf(string(pidData), "%d", &pid)

	process, err := os.FindProcess(pid)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error finding process: %v\n", err)
		os.Exit(1)
	}

	if err := process.Signal(syscall.SIGTERM); err != nil {
		fmt.Fprintf(os.Stderr, "Error stopping process: %v\n", err)
		os.Exit(1)
	}

	os.Remove(pidFile)
	fmt.Printf("Daemon stopped (PID %d)\n", pid)
}

func checkDaemonStatus() {
	if isDaemonRunning() {
		pidData, _ := os.ReadFile(pidFile)
		fmt.Printf("Daemon is running (PID %s)\n", string(pidData))
		fmt.Printf("Logs: %s\n", logFile)
	} else {
		fmt.Println("Daemon is not running")
	}
}

func isDaemonRunning() bool {
	if _, err := os.Stat(pidFile); os.IsNotExist(err) {
		return false
	}

	pidData, err := os.ReadFile(pidFile)
	if err != nil {
		return false
	}

	var pid int
	fmt.Sscanf(string(pidData), "%d", &pid)

	process, err := os.FindProcess(pid)
	if err != nil {
		return false
	}

	if err := process.Signal(syscall.Signal(0)); err != nil {
		os.Remove(pidFile)
		return false
	}

	return true
}

func getExecutablePath() (string, error) {
	execPath, err := os.Executable()
	if err != nil {
		return "", err
	}
	return filepath.EvalSymlinks(execPath)
}
