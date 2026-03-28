package registry

import (
	"context"
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/zUZWqEHF/epoch/cocoon"
	"github.com/zUZWqEHF/epoch/s3"
)

// Puller is a high-level helper for vk-cocoon integration.
// It provides automatic snapshot pulling with caching and pre-warming.
type Puller struct {
	reg   *Registry
	paths *cocoon.Paths

	mu     sync.Mutex
	pulled map[string]bool // name:tag → pulled
}

// NewPuller creates a Puller for use by vk-cocoon.
// It reads TOS credentials from the k8s ConfigMap "agent-env".
func NewPuller(cocoonRootDir, namespace, configmap string) (*Puller, error) {
	cfg, err := s3.ConfigFromConfigMap(namespace, configmap, "epoch/")
	if err != nil {
		// Fallback to env/s3.env
		cfg, err = s3.ConfigFromEnv("epoch/")
		if err != nil {
			return nil, fmt.Errorf("TOS credentials not available: %w", err)
		}
	}
	return &Puller{
		reg:    New(s3.New(cfg)),
		paths:  cocoon.NewPaths(cocoonRootDir),
		pulled: make(map[string]bool),
	}, nil
}

// NewPullerFromConfig creates a Puller with explicit TOS config.
func NewPullerFromConfig(cfg *s3.Config, cocoonRootDir string) *Puller {
	cfg.Prefix = "epoch/"
	return &Puller{
		reg:    New(s3.New(cfg)),
		paths:  cocoon.NewPaths(cocoonRootDir),
		pulled: make(map[string]bool),
	}
}

// EnsureSnapshot ensures a snapshot is available locally.
// If not present, pulls it from Epoch. Thread-safe and idempotent.
func (p *Puller) EnsureSnapshot(ctx context.Context, name string) error {
	return p.EnsureSnapshotTag(ctx, name, "latest")
}

// EnsureSnapshotTag ensures a specific tag of a snapshot is available locally.
func (p *Puller) EnsureSnapshotTag(ctx context.Context, name, tag string) error {
	ref := name + ":" + tag

	p.mu.Lock()
	if p.pulled[ref] {
		p.mu.Unlock()
		return nil
	}
	p.mu.Unlock()

	// Check if already exists locally.
	if cocoon.SnapshotExists(p.paths, name) {
		p.mu.Lock()
		p.pulled[ref] = true
		p.mu.Unlock()
		return nil
	}

	// Pull from registry.
	log.Printf("[epoch] pulling snapshot %s ...", ref)
	start := time.Now()
	_, err := p.reg.Pull(ctx, p.paths, name, tag, func(msg string) {
		log.Printf("[epoch] %s", msg)
	})
	if err != nil {
		return fmt.Errorf("epoch pull %s: %w", ref, err)
	}
	log.Printf("[epoch] snapshot %s pulled in %s", ref, time.Since(start).Round(time.Second))

	p.mu.Lock()
	p.pulled[ref] = true
	p.mu.Unlock()
	return nil
}

// PreWarm pulls multiple snapshots concurrently at startup.
// Non-blocking — runs in the background.
func (p *Puller) PreWarm(snapshots []string) {
	go func() {
		ctx := context.Background()
		var wg sync.WaitGroup
		for _, name := range snapshots {
			wg.Add(1)
			go func(n string) {
				defer wg.Done()
				if err := p.EnsureSnapshot(ctx, n); err != nil {
					log.Printf("[epoch] pre-warm %s failed: %v", n, err)
				}
			}(name)
		}
		wg.Wait()
		log.Printf("[epoch] pre-warm complete (%d snapshots)", len(snapshots))
	}()
}

// ListRemote returns all repositories in the remote registry.
func (p *Puller) ListRemote(ctx context.Context) ([]string, error) {
	cat, err := p.reg.GetCatalog(ctx)
	if err != nil {
		return nil, err
	}
	names := make([]string, 0, len(cat.Repositories))
	for n := range cat.Repositories {
		names = append(names, n)
	}
	return names, nil
}
