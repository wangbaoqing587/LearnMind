// Adapted from upstream internal/logger/llm_logger.go (MIT). See licenses/ThirdPartyNotices.txt.
package logger

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

var llmDebug struct {
	mu      sync.Mutex
	enabled bool
	dir     string
}

func init() {
	configureLLMDebugLog()
}

func configureLLMDebugLog() {
	val := strings.TrimSpace(os.Getenv("LLM_DEBUG_LOG"))
	if val == "" || val == "false" || val == "0" {
		return
	}

	var dir string
	if val == "true" || val == "1" {
		dir = resolveLLMDebugDir()
	} else {
		dir = val
	}
	if dir == "" {
		dir = "llm_debug"
	}

	// Records hold full prompts and model replies: keep them to the service user.
	if err := os.MkdirAll(dir, 0o700); err != nil {
		fmt.Fprintf(os.Stderr, "llm_debug: failed to create dir %s: %v\n", dir, err)
		return
	}

	llmDebug.dir = dir
	llmDebug.enabled = true

	go cleanupOldDebugFiles(dir, 7*24*time.Hour)

	fmt.Fprintf(os.Stderr, "llm_debug: LLM debug log enabled → %s/\n", dir)
}

func resolveLLMDebugDir() string {
	if logPath := strings.TrimSpace(os.Getenv("LOG_PATH")); logPath != "" {
		return filepath.Join(filepath.Dir(logPath), "llm_debug")
	}
	if macPath := defaultMacAppLogPath(); macPath != "" {
		return filepath.Join(filepath.Dir(macPath), "llm_debug")
	}
	return "llm_debug"
}

// cleanupOldDebugFiles removes files older than maxAge from the debug directory.
func cleanupOldDebugFiles(dir string, maxAge time.Duration) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	cutoff := time.Now().Add(-maxAge)
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		info, err := e.Info()
		if err != nil {
			continue
		}
		if info.ModTime().Before(cutoff) {
			_ = os.Remove(filepath.Join(dir, e.Name()))
		}
	}
}
