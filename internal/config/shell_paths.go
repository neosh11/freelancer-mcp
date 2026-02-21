package config

import (
	"path/filepath"
	"strings"
	"sync"
)

const (
	sharedShellFolderName = "homebrew-taps"
	freelancerMCPID       = "freelancer-mcp"
)

var (
	shellConfigDirMu       sync.RWMutex
	shellConfigDirOverride string
)

func SetShellConfigDirForTests(path string) func() {
	shellConfigDirMu.Lock()
	prev := shellConfigDirOverride
	shellConfigDirOverride = strings.TrimSpace(path)
	shellConfigDirMu.Unlock()
	return func() {
		shellConfigDirMu.Lock()
		shellConfigDirOverride = prev
		shellConfigDirMu.Unlock()
	}
}

func SharedShellConfigDir() string {
	shellConfigDirMu.RLock()
	override := strings.TrimSpace(shellConfigDirOverride)
	shellConfigDirMu.RUnlock()
	if override != "" {
		return override
	}

	return filepath.Join(userConfigRoot(), sharedShellFolderName)
}

func SharedShellDiscoveryDir() string {
	return filepath.Join(SharedShellConfigDir(), "discovery")
}

func SharedShellInstancesDir() string {
	return filepath.Join(SharedShellDiscoveryDir(), "instances")
}

func SharedShellManifestsDir() string {
	return filepath.Join(SharedShellDiscoveryDir(), "manifests")
}

func FreelancerShellManifestPath() string {
	return filepath.Join(SharedShellManifestsDir(), freelancerMCPID+".json")
}

func FreelancerInstanceDescriptorPath(instanceID string) string {
	name := freelancerMCPID + "__" + sanitizeFilename(instanceID) + ".json"
	return filepath.Join(SharedShellInstancesDir(), name)
}

func FreelancerInstanceDescriptorGlob() string {
	return filepath.Join(SharedShellInstancesDir(), freelancerMCPID+"__*.json")
}

func sanitizeFilename(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "unknown"
	}
	replacer := strings.NewReplacer(
		"/", "_",
		"\\", "_",
		":", "_",
		"*", "_",
		"?", "_",
		"\"", "_",
		"<", "_",
		">", "_",
		"|", "_",
	)
	return replacer.Replace(trimmed)
}
