package discovery

import (
	"encoding/json"
	"os"
	"testing"
	"time"

	"github.com/neosh11/freelancer-mcp/internal/config"
)

func TestRegistrarWritesAndRemovesDescriptor(t *testing.T) {
	restoreShellDir := config.SetShellConfigDirForTests(t.TempDir())
	defer restoreShellDir()
	restoreConfigDir := config.SetConfigDirForTests(t.TempDir())
	defer restoreConfigDir()

	registrar, err := Start(Options{
		ServerVersion:     "0.3.0-test",
		Transport:         "stdio",
		HeartbeatInterval: 60 * time.Millisecond,
	})
	if err != nil {
		t.Fatalf("Start failed: %v", err)
	}
	if registrar == nil {
		t.Fatal("expected registrar instance")
	}

	descriptorPath := registrar.DescriptorPath()
	if descriptorPath == "" {
		t.Fatal("expected descriptor path")
	}
	if _, err := os.Stat(descriptorPath); err != nil {
		t.Fatalf("descriptor file missing: %v", err)
	}
	if _, err := os.Stat(config.FreelancerShellManifestPath()); err != nil {
		t.Fatalf("extension manifest file missing: %v", err)
	}

	first := mustReadDescriptor(t, descriptorPath)
	time.Sleep(650 * time.Millisecond)
	second := mustReadDescriptor(t, descriptorPath)
	if second.LastHeartbeatUTC == first.LastHeartbeatUTC {
		t.Fatalf("expected heartbeat timestamp to change; first=%s second=%s", first.LastHeartbeatUTC, second.LastHeartbeatUTC)
	}

	if err := registrar.Stop(); err != nil {
		t.Fatalf("Stop failed: %v", err)
	}
	if _, err := os.Stat(descriptorPath); !os.IsNotExist(err) {
		t.Fatalf("expected descriptor file removed on stop, err=%v", err)
	}
}

func TestStartDisabledByEnv(t *testing.T) {
	restoreShellDir := config.SetShellConfigDirForTests(t.TempDir())
	defer restoreShellDir()
	restoreConfigDir := config.SetConfigDirForTests(t.TempDir())
	defer restoreConfigDir()

	t.Setenv("FREELANCER_DISCOVERY_DISABLED", "true")
	registrar, err := Start(Options{ServerVersion: "0.3.0-test"})
	if err != nil {
		t.Fatalf("Start failed: %v", err)
	}
	if registrar != nil {
		t.Fatal("expected nil registrar when discovery is disabled")
	}
}

func mustReadDescriptor(t *testing.T, path string) InstanceDescriptor {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read descriptor failed: %v", err)
	}
	var descriptor InstanceDescriptor
	if err := json.Unmarshal(raw, &descriptor); err != nil {
		t.Fatalf("decode descriptor failed: %v", err)
	}
	return descriptor
}
