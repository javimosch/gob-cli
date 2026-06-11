package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// masterPassword is set via --password flag or GOB_CLI_PASSWORD env var.
var masterPassword string

// backupEffectivePassword returns the per-backup password if set, else master.
func backupEffectivePassword(b *BackupConfig) string {
	if b.Password != "" {
		return b.Password
	}
	return masterPassword
}

// runBackup executes a single backup job.
func runBackup(b *BackupConfig) error {
	log.Printf("backup[%s]: starting", b.Name)

	// 1. Create temp dir for current sync
	tmpDir, err := os.MkdirTemp("", "gob-"+b.Name+"-")
	if err != nil {
		return fmt.Errorf("temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	// 2. Sync the source to local temp
	localPath := filepath.Join(tmpDir, filepath.Base(b.Source))
	if err := syncSource(b.Source, localPath); err != nil {
		return fmt.Errorf("sync: %v", err)
	}

	// 3. Stat the synced file
	fi, err := os.Stat(localPath)
	if err != nil {
		return fmt.Errorf("stat %s: %v", localPath, err)
	}
	if fi.Size() == 0 {
		log.Printf("backup[%s]: source is empty, skipping", b.Name)
		return nil
	}

	// 4. Compute SHA256
	data, err := os.ReadFile(localPath)
	if err != nil {
		return fmt.Errorf("read %s: %v", localPath, err)
	}
	hash := sha256.Sum256(data)
	shaHex := hex.EncodeToString(hash[:])

	// 5. Ensure dest dir exists
	destDir := b.Dest
	if destDir == "" {
		destDir = filepath.Join(defaultBackupDir(), b.Name)
	}
	if err := os.MkdirAll(destDir, 0755); err != nil {
		return fmt.Errorf("mkdir %s: %v", destDir, err)
	}

	// 6. Check if this SHA already exists
	existing, err := listZips(destDir)
	if err != nil {
		return fmt.Errorf("list zips: %v", err)
	}

	shaPrefix := shaHex[:16]
	for _, z := range existing {
		if strings.Contains(z, shaPrefix) {
			log.Printf("backup[%s]: SHA %s already backed up, skipping", b.Name, shaPrefix)
			return nil
		}
	}

	// 7. Create password-protected zip
	timestamp := time.Now().UTC().Format("20060102_150405")
	zipName := fmt.Sprintf("%s_%s_%s.zip", b.Name, timestamp, shaPrefix)
	zipPath := filepath.Join(destDir, zipName)

	password := backupEffectivePassword(b)
	if err := createZip(localPath, zipPath, password); err != nil {
		return fmt.Errorf("zip: %v", err)
	}

	log.Printf("backup[%s]: created %s (SHA=%s, size=%d)", b.Name, zipPath, shaPrefix, fi.Size())

	// 8. Enforce retention — keep only the N most recent unique-SHA zips
	if err := enforceRetention(destDir, b.Retention); err != nil {
		log.Printf("backup[%s]: retention error: %v", b.Name, err)
	}

	return nil
}

// syncSource copies a file from source to local path.
// source can be "host:path" (rsync over SSH) or a local "/path/to/file".
func syncSource(source, localPath string) error {
	if strings.Contains(source, ":") {
		// Remote: rsync over SSH
		return runCmd("rsync", "-a", "--no-motd", source, localPath)
	}
	// Local: copy
	return runCmd("cp", "-a", source, localPath)
}

// createZip creates a password-protected zip using the system `zip` command.
// Falls back to no password if the password is empty.
func createZip(src, zipPath, password string) error {
	if password != "" {
		return runCmd("zip", "-P", password, "-j", zipPath, src)
	}
	return runCmd("zip", "-j", zipPath, src)
}

// listZips returns all .zip files in a directory, sorted by name (which includes
// timestamps, so this doubles as chronological ordering).
func listZips(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	var zips []string
	for _, e := range entries {
		if strings.HasSuffix(e.Name(), ".zip") && !e.IsDir() {
			zips = append(zips, e.Name())
		}
	}
	sort.Strings(zips)
	return zips, nil
}

// enforceRetention keeps only the retention-latest unique-SHA zips.
// It deduplicates by SHA prefix so that identical file content across
// different timestamps only counts once.
func enforceRetention(dir string, retention int) error {
	if retention <= 0 {
		retention = 7
	}

	zips, err := listZips(dir)
	if err != nil {
		return err
	}
	if len(zips) <= retention {
		return nil
	}

	// Group by SHA prefix, keeping only the newest entry for each SHA.
	seen := make(map[string]string) // sha → newest zip name
	order := []string{}             // insertion order of distinct SHAs (oldest first)

	for _, z := range zips {
		parts := strings.Split(z, "_")
		if len(parts) < 3 {
			continue
		}
		shaPart := strings.TrimSuffix(parts[len(parts)-1], ".zip")
		prev, exists := seen[shaPart]
		if !exists {
			seen[shaPart] = z
			order = append(order, shaPart)
		} else {
			// Keep only the newer one (zips are sorted ascending by name)
			if z > prev {
				// Remove the older one
				os.Remove(filepath.Join(dir, prev))
				seen[shaPart] = z
			} else {
				os.Remove(filepath.Join(dir, z))
			}
		}
	}

	// Now we have one zip per unique SHA, ordered by oldest SHA first.
	// Remove oldest until we're at retention.
	zips, _ = listZips(dir)
	sort.Strings(zips)

	for len(zips) > retention {
		remove := zips[0]
		if err := os.Remove(filepath.Join(dir, remove)); err != nil {
			log.Printf("retention: remove %s: %v", remove, err)
		} else {
			log.Printf("retention: pruned %s", remove)
		}
		zips = zips[1:]
	}

	return nil
}

// runCmd runs a command with args and returns an error if it fails.
func runCmd(name string, args ...string) error {
	cmd := exec.Command(name, args...)
	cmd.Stdout = nil
	cmd.Stderr = nil
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("%s %s: %s", name, strings.Join(args, " "), strings.TrimSpace(string(out)))
	}
	return nil
}

// defaultBackupDir returns ~/gob-backups.
func defaultBackupDir() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return "/tmp/gob-backups"
	}
	return filepath.Join(home, "gob-backups")
}
