package iam

import (
	"context"
	"log"
	"sync"
	"time"

	"github.com/gatedock/gatedock/internal/store"
)

// Engine loads and refreshes PolicySnapshot from the store.
type Engine struct {
	Store    store.Store
	Holder   SnapshotHolder
	Interval time.Duration

	mu      sync.Mutex
	lastVer int64
}

// NewEngine builds an engine with a default poll interval.
func NewEngine(st store.Store, interval time.Duration) *Engine {
	if interval <= 0 {
		interval = 3 * time.Second
	}
	return &Engine{Store: st, Interval: interval}
}

// Snapshot returns the latest snapshot, loading once if needed.
func (e *Engine) Snapshot() *PolicySnapshot {
	if e == nil {
		return nil
	}
	if s := e.Holder.Load(); s != nil {
		return s
	}
	_ = e.Reload(context.Background())
	return e.Holder.Load()
}

// Reload rebuilds the snapshot from the database.
func (e *Engine) Reload(ctx context.Context) error {
	if e == nil || e.Store == nil {
		return nil
	}
	version, err := e.Store.GetPolicyVersion(ctx)
	if err != nil {
		return err
	}
	principals, err := e.Store.ListPrincipals(ctx)
	if err != nil {
		return err
	}
	edges, err := e.Store.ListPrincipalEdges(ctx)
	if err != nil {
		return err
	}
	grants, err := e.Store.ListAllGrants(ctx)
	if err != nil {
		return err
	}
	apps, err := e.Store.ListDockedApps(ctx)
	if err != nil {
		return err
	}
	settings := map[string]string{}
	if v, err := e.Store.GetMeta(ctx, "instance"); err == nil {
		settings["instance"] = v
	}
	idx := ProvidersFromApps(apps)
	snapPrincipals := SnapshotPrincipals(principals, apps)
	filtered := FilterInactiveManagedRoleGrants(FilterInactiveGrants(grants, idx), principals, apps)
	snap := BuildSnapshot(version, snapPrincipals, edges, filtered, apps, settings, time.Now().UTC())
	snap.Providers = idx
	e.Holder.Store(snap)
	e.mu.Lock()
	e.lastVer = version
	e.mu.Unlock()
	return nil
}

// ReloadIfChanged reloads when policy_version advanced. DB errors keep the last snapshot.
func (e *Engine) ReloadIfChanged(ctx context.Context) {
	if e == nil || e.Store == nil {
		return
	}
	version, err := e.Store.GetPolicyVersion(ctx)
	if err != nil {
		log.Printf("policy snapshot poll: %v (keeping last known snapshot)", err)
		return
	}
	e.mu.Lock()
	same := e.Holder.Load() != nil && version == e.lastVer
	e.mu.Unlock()
	if same {
		return
	}
	if err := e.Reload(ctx); err != nil {
		log.Printf("policy snapshot reload: %v (keeping last known snapshot)", err)
	}
}

// StartPoller polls policy_version until ctx is cancelled.
func (e *Engine) StartPoller(ctx context.Context) {
	if e == nil {
		return
	}
	go func() {
		t := time.NewTicker(e.Interval)
		defer t.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-t.C:
				e.ReloadIfChanged(context.Background())
			}
		}
	}()
}
