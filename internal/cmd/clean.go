package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/charmbracelet/crush/internal/config"
)

// cleanDir is the scratch directory a --clean start keeps its config and
// data in. Execute removes it on the way out.
var cleanDir string

// startClean points every place Crush keeps config and data at a fresh scratch
// directory and turns on clean mode, so project and user settings are ignored.
// Saved provider API keys are copied into the scratch data; OAuth credentials
// are excluded.
func startClean() error {
	dir, err := os.MkdirTemp("", "crush-clean-*")
	if err != nil {
		return fmt.Errorf("failed to create a scratch directory for --clean: %w", err)
	}
	cleanDir = dir
	// Copy saved provider API keys into the scratch data before the global
	// paths move there. Model-provider OAuth credentials are not carried over.
	if err := config.CopyAPIKeys(config.GlobalConfigData(), filepath.Join(dir, "data", "crush.json")); err != nil {
		return fmt.Errorf("failed to carry provider API keys into --clean: %w", err)
	}
	for key, value := range map[string]string{
		"CRUSH_CLEAN":         "true",
		"CRUSH_GLOBAL_CONFIG": filepath.Join(dir, "config"),
		"CRUSH_GLOBAL_DATA":   filepath.Join(dir, "data"),
		"CRUSH_CACHE_DIR":     filepath.Join(dir, "cache"),
		"CRUSH_SKILLS_DIR":    filepath.Join(dir, "skills"),
		"CRUSH_DATA_DIR":      filepath.Join(dir, "project"),
		// A shared server runs with its own config, so a clean start
		// always runs on its own.
		"CRUSH_CLIENT_SERVER": "false",
	} {
		if err := os.Setenv(key, value); err != nil {
			return fmt.Errorf("failed to set up --clean: %w", err)
		}
	}
	return nil
}
