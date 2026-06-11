package main

import (
	"log"
	"sync"
	"time"
)

// scheduler manages periodic backup runs.
type scheduler struct {
	cfg     *Config
	mu      sync.RWMutex
	stopCh  chan struct{}
	running bool
}

var globalScheduler = &scheduler{
	stopCh: make(chan struct{}),
}

// ReloadConfig reloads the config from disk and updates the scheduler.
func (s *scheduler) ReloadConfig() error {
	cfg, err := LoadConfig()
	if err != nil {
		return err
	}
	s.mu.Lock()
	s.cfg = cfg
	s.mu.Unlock()
	return nil
}

// Start begins the hourly backup loop.
func (s *scheduler) Start() {
	s.mu.Lock()
	if s.running {
		s.mu.Unlock()
		return
	}
	s.running = true
	s.mu.Unlock()

	// Load initial config
	if err := s.ReloadConfig(); err != nil {
		log.Printf("scheduler: load config: %v", err)
	}

	go s.loop()
}

// Stop signals the scheduler to stop after the current iteration.
func (s *scheduler) Stop() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.running {
		close(s.stopCh)
		s.running = false
	}
}

// loop runs backup checks every hour.
func (s *scheduler) loop() {
	log.Printf("scheduler: started (interval=1h)")

	// Run once immediately on start
	s.runCycle()

	ticker := time.NewTicker(1 * time.Hour)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			s.runCycle()
		case <-s.stopCh:
			log.Printf("scheduler: stopped")
			return
		}
	}
}

// runCycle executes all enabled backups.
func (s *scheduler) runCycle() {
	s.mu.RLock()
	cfg := s.cfg
	s.mu.RUnlock()

	if cfg == nil || len(cfg.Backups) == 0 {
		log.Printf("scheduler: no backups configured")
		return
	}

	for i := range cfg.Backups {
		b := &cfg.Backups[i]
		if !b.Enabled {
			continue
		}
		if err := runBackup(b); err != nil {
			log.Printf("scheduler: backup[%s] failed: %v", b.Name, err)
		}
	}
}
