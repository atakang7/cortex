package config

import (
	"os"
	"path/filepath"
	"strings"
)

// candidatePaths lists the config files to layer, least specific first.
func candidatePaths() []string {
	var paths []string

	if dir := userConfigDir(); dir != "" {
		paths = append(paths, filepath.Join(dir, "cortex", "config.yaml"))
	}

	paths = append(paths, "cortex.yaml")

	return paths
}

func userConfigDir() string {
	if dir := strings.TrimSpace(os.Getenv("XDG_CONFIG_HOME")); dir != "" {
		return dir
	}

	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}

	return filepath.Join(home, ".config")
}

// userConfigPath returns the path to the user-level config file, or "" if the
// config dir cannot be resolved.
func userConfigPath() string {
	dir := userConfigDir()
	if dir == "" {
		return ""
	}
	return filepath.Join(dir, "cortex", "config.yaml")
}

// UserDir is cortex's per-user directory (the one holding config.yaml), or ""
// when the platform has none. Model preferences and the catalog cache live
// here so choosing a model never needs the config file.
func UserDir() string {
	dir := userConfigDir()
	if dir == "" {
		return ""
	}
	return filepath.Join(dir, "cortex")
}
