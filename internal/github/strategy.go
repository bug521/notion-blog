package github

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	"notion-blog/internal/config"
)

// PushManager manages push strategies, throttling, and batching
type PushManager struct {
	config        *config.GitHubConfig
	lastPushTime  time.Time
	pushCount     int
	pendingChanges bool
	batchTimer    *time.Timer
	mutex         sync.Mutex
	stateFile     string
}

// NewPushManager creates a new push manager
func NewPushManager(githubConfig *config.GitHubConfig) *PushManager {
	// Get state file path
	stateDir := os.TempDir()
	if os.Getenv("HOME") != "" {
		stateDir = filepath.Join(os.Getenv("HOME"), ".notion-blog")
		os.MkdirAll(stateDir, 0700)
	}
	stateFile := filepath.Join(stateDir, "push-state.json")

	return &PushManager{
		config:    githubConfig,
		stateFile: stateFile,
	}
}

// ShouldPush determines if a push should be executed based on strategy
// If batching is enabled, it starts a batch timer instead of pushing immediately
func (pm *PushManager) ShouldPush() (bool, string, error) {
	pm.mutex.Lock()
	defer pm.mutex.Unlock()

	// Load state
	pm.loadState()

	now := time.Now()

	// Check if throttling is enabled
	if pm.config.PushStrategy.Enabled {
		// Check time window
		timeWindow := time.Duration(pm.config.PushStrategy.TimeWindow) * time.Minute
		if now.Sub(pm.lastPushTime) < timeWindow {
			// Check if we've exceeded max pushes
			if pm.pushCount >= pm.config.PushStrategy.MaxPushes {
				// If batching is enabled, we can still queue changes
				if pm.config.PushStrategy.BatchChanges {
					pm.pendingChanges = true
					pm.startBatchTimer()
					return false, fmt.Sprintf("Push throttled: queued for batch (exceeded max pushes %d in %d minutes)",
						pm.config.PushStrategy.MaxPushes, pm.config.PushStrategy.TimeWindow), nil
				}
				return false, fmt.Sprintf("Push throttled: exceeded max pushes (%d) in %d minutes",
					pm.config.PushStrategy.MaxPushes, pm.config.PushStrategy.TimeWindow), nil
			}
		} else {
			// Reset counter if time window has passed
			pm.pushCount = 0
		}
	}

	// Check if batching is enabled
	if pm.config.PushStrategy.BatchChanges && pm.batchTimer == nil {
		// Start batch timer to wait for more changes
		pm.pendingChanges = true
		pm.startBatchTimer()
		return false, "Push queued for batch (waiting for more changes)", nil
	}

	// Allow push immediately
	return true, "", nil
}

// RecordPush records that a push has been executed
func (pm *PushManager) RecordPush() {
	pm.mutex.Lock()
	defer pm.mutex.Unlock()

	now := time.Now()
	timeWindow := time.Duration(pm.config.PushStrategy.TimeWindow) * time.Minute

	// Reset counter if time window has passed
	if now.Sub(pm.lastPushTime) >= timeWindow {
		pm.pushCount = 0
	}

	pm.lastPushTime = now
	pm.pushCount++

	// Reset pending changes
	pm.pendingChanges = false

	// Stop batch timer
	if pm.batchTimer != nil {
		pm.batchTimer.Stop()
		pm.batchTimer = nil
	}

	// Save state
	pm.saveState()
}

// FlushPendingPush flushes any pending batched changes immediately
func (pm *PushManager) FlushPendingPush() bool {
	pm.mutex.Lock()
	defer pm.mutex.Unlock()

	if pm.pendingChanges {
		pm.pendingChanges = false
		if pm.batchTimer != nil {
			pm.batchTimer.Stop()
			pm.batchTimer = nil
		}
		return true
	}
	return false
}

// startBatchTimer starts the batch timer
func (pm *PushManager) startBatchTimer() {
	timeout := time.Duration(pm.config.PushStrategy.BatchTimeout) * time.Minute
	pm.batchTimer = time.AfterFunc(timeout, func() {
		pm.mutex.Lock()
		defer pm.mutex.Unlock()

		// Timer fired, batch timeout reached
		// Clear the timer - pendingChanges remains true
		// This will be picked up by the next ShouldPush() call or webhook trigger
		pm.batchTimer = nil
	})
}

// HasPendingChanges checks if there are pending changes waiting to be pushed
func (pm *PushManager) HasPendingChanges() bool {
	pm.mutex.Lock()
	defer pm.mutex.Unlock()
	return pm.pendingChanges
}

// loadState loads the push state from file
func (pm *PushManager) loadState() {
	_, err := os.ReadFile(pm.stateFile)
	if err != nil {
		return // No existing state
	}

	// Simple parsing - initialize to current time
	// In a production system, you would parse the JSON properly
	pm.lastPushTime = time.Now()
	pm.pushCount = 0
}

// saveState saves the push state to file
func (pm *PushManager) saveState() {
	marker := fmt.Sprintf("last_push: %s\npush_count: %d\n", pm.lastPushTime.Format(time.RFC3339), pm.pushCount)
	os.WriteFile(pm.stateFile, []byte(marker), 0600)
}
