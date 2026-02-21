package discovery

import (
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"

	"github.com/neosh11/freelancer-mcp/internal/config"
)

type Options struct {
	ServerVersion     string
	Transport         string
	HeartbeatInterval time.Duration
}

type Registrar struct {
	instanceID        string
	version           string
	transport         string
	startedAt         time.Time
	heartbeatInterval time.Duration
	descriptorPath    string
	extensionManifest string
	stopCh            chan struct{}
	doneCh            chan struct{}
	stopOnce          sync.Once
}

func Start(opts Options) (*Registrar, error) {
	if discoveryDisabled() {
		return nil, nil
	}

	heartbeat := normalizeHeartbeatInterval(opts.HeartbeatInterval)
	transport := strings.TrimSpace(opts.Transport)
	if transport == "" {
		transport = defaultTransport
	}
	version := strings.TrimSpace(opts.ServerVersion)
	if version == "" {
		version = "0.0.0-dev"
	}

	if err := os.MkdirAll(config.SharedShellInstancesDir(), 0o755); err != nil {
		return nil, err
	}
	if err := os.MkdirAll(config.SharedShellManifestsDir(), 0o755); err != nil {
		return nil, err
	}

	manifest, err := BuildExtensionManifest(version)
	if err != nil {
		return nil, err
	}
	manifestPath := config.FreelancerShellManifestPath()
	if err := writeJSONFileAtomic(manifestPath, manifest); err != nil {
		return nil, err
	}

	instanceID := uuid.NewString()
	now := time.Now().UTC()
	registrar := &Registrar{
		instanceID:        instanceID,
		version:           version,
		transport:         transport,
		startedAt:         now,
		heartbeatInterval: heartbeat,
		descriptorPath:    config.FreelancerInstanceDescriptorPath(instanceID),
		extensionManifest: manifestPath,
		stopCh:            make(chan struct{}),
		doneCh:            make(chan struct{}),
	}
	if err := registrar.writeHeartbeat(now); err != nil {
		return nil, err
	}

	go registrar.runHeartbeat()
	return registrar, nil
}

func (r *Registrar) Stop() error {
	if r == nil {
		return nil
	}
	r.stopOnce.Do(func() {
		close(r.stopCh)
	})
	<-r.doneCh
	return nil
}

func (r *Registrar) InstanceID() string {
	if r == nil {
		return ""
	}
	return r.instanceID
}

func (r *Registrar) DescriptorPath() string {
	if r == nil {
		return ""
	}
	return r.descriptorPath
}

func (r *Registrar) runHeartbeat() {
	ticker := time.NewTicker(r.heartbeatInterval)
	defer ticker.Stop()
	defer close(r.doneCh)
	defer func() {
		_ = os.Remove(r.descriptorPath)
	}()

	for {
		select {
		case <-ticker.C:
			_ = r.writeHeartbeat(time.Now().UTC())
		case <-r.stopCh:
			return
		}
	}
}

func (r *Registrar) writeHeartbeat(heartbeatAt time.Time) error {
	payload := InstanceDescriptor{
		DescriptorVersion: DescriptorVersion,
		MCPID:             MCPID,
		InstanceID:        r.instanceID,
		Version:           r.version,
		PID:               os.Getpid(),
		StartedAtUTC:      r.startedAt.UTC().Format(time.RFC3339Nano),
		LastHeartbeatUTC:  heartbeatAt.UTC().Format(time.RFC3339Nano),
		Transport:         r.transport,
		Health:            "healthy",
		ManifestRef:       r.extensionManifest,
		DataNamespace:     defaultDataNamespace,
	}
	return writeJSONFileAtomic(r.descriptorPath, payload)
}

func normalizeHeartbeatInterval(value time.Duration) time.Duration {
	if value == 0 {
		return defaultHeartbeatSeconds * time.Second
	}
	min := time.Duration(minHeartbeatMillis) * time.Millisecond
	if value < min {
		return min
	}
	return value
}

func discoveryDisabled() bool {
	for _, key := range []string{discoveryDisableEnv, discoveryDisableEnvCompatAlias} {
		value := strings.ToLower(strings.TrimSpace(os.Getenv(key)))
		if value == "" {
			continue
		}
		if value == "1" || value == "true" || value == "yes" || value == "on" {
			return true
		}
		if parsed, err := strconv.ParseBool(value); err == nil && parsed {
			return true
		}
	}
	return false
}
