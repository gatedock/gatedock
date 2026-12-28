// Package core registers Core Docked Apps (IAM Admin, App Inventory, Audit Log Viewer, API Docs).
//
// Each app is a mounted React bundle built from web/core-apps and embedded in
// the binary. GateDock serves the bundle from the app's module URL; the Console
// mounts it with MountedApp, the same contract as any external mounted app.
package core

import (
	"context"
	"embed"
	"encoding/json"
	"io/fs"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/gatedock/gatedock/internal/discovery"
	"github.com/gatedock/gatedock/internal/store"
)

// CoreAppsDevURLEnv is the Vite origin for Core Docked App HMR
// (for example http://localhost:5175). Honored only when the Gateway
// starts in --dev mode; see RegisterWithDevURL.
const CoreAppsDevURLEnv = "GATEDOCK_CORE_APPS_DEV_URL"

// Built mounted ESM bundles (one file per Core Docked App).
//
//go:embed ui/*.js
var uiFS embed.FS

// DevAppsURLFromEnv returns the trimmed Core Docked Apps Vite origin, or "".
func DevAppsURLFromEnv() string {
	return strings.TrimRight(strings.TrimSpace(os.Getenv(CoreAppsDevURLEnv)), "/")
}

// Register installs core Docked Apps into the inventory and returns HTTP handlers keyed by instance id.
// When GATEDOCK_CORE_APPS_DEV_URL is set, each app's discovery Entry points at
// the matching Vite module so the Console can HMR Core Docked Apps in local dev.
func Register(ctx context.Context, st store.Store) (map[string]http.Handler, error) {
	return RegisterWithDevURL(ctx, st, DevAppsURLFromEnv())
}

// RegisterWithDevURL is Register with an explicit HMR origin. Pass "" to keep
// the embedded /ui/<id>.js entries. cmd/gatedock only forwards the env value
// when running with --dev so production binaries keep the embedded bundles.
func RegisterWithDevURL(ctx context.Context, st store.Store, devURL string) (map[string]http.Handler, error) {
	devURL = strings.TrimRight(strings.TrimSpace(devURL), "/")
	handlers := map[string]http.Handler{
		"iam":       serveCoreApp("iam"),
		"inventory": serveCoreApp("inventory"),
		"audit":     serveCoreApp("audit"),
		"apidocs":   serveCoreApp("apidocs"),
	}
	defs := []struct {
		id   string
		doc  discovery.Document
		perm discovery.PermissionsCatalog
	}{
		{
			id: "iam",
			doc: discovery.Document{
				DiscoveryVersion: "0.1", Name: "IAM Admin", Version: "0.1.0",
				UIMode: discovery.UIModeMounted, Entry: coreAppEntry("iam", devURL),
				Nav: []discovery.NavItem{
					{Category: "Admin", Label: "Users & Permissions", Path: "/", RequiredPermission: "/iam/*", Order: 10, Icon: "users"},
				},
				Routes: []discovery.Route{
					{Path: "/ui/*", Methods: []string{"GET"}, Requires: strPtr("/iam/*")},
					{Path: "/*", Methods: []string{"GET", "POST", "PUT", "PATCH", "DELETE"}, Requires: strPtr("/iam/*")},
				},
				Health: &discovery.Health{Path: "/healthz"},
			},
			perm: discovery.PermissionsCatalog{Categories: []discovery.PermissionCategory{
				{Category: "Routes", Path: "/iam", Label: "IAM Admin", Children: []discovery.PermissionNode{
					{Path: "/iam/*", Label: "Full IAM Admin"},
				}},
			}},
		},
		{
			id: "inventory",
			doc: discovery.Document{
				DiscoveryVersion: "0.1", Name: "App Inventory", Version: "0.1.0",
				UIMode: discovery.UIModeMounted, Entry: coreAppEntry("inventory", devURL),
				Nav: []discovery.NavItem{
					{Category: "Admin", Label: "Docked Apps", Path: "/", RequiredPermission: "/inventory/*", Order: 20, Icon: "boxes"},
				},
				Routes: []discovery.Route{
					{Path: "/ui/*", Methods: []string{"GET"}, Requires: strPtr("/inventory/*")},
					{Path: "/*", Methods: []string{"GET", "POST", "PUT", "PATCH", "DELETE"}, Requires: strPtr("/inventory/*")},
				},
				Health: &discovery.Health{Path: "/healthz"},
			},
			perm: discovery.PermissionsCatalog{Categories: []discovery.PermissionCategory{
				{Category: "Routes", Path: "/inventory", Label: "App Inventory", Children: []discovery.PermissionNode{
					{Path: "/inventory/*", Label: "Manage Docked Apps"},
				}},
			}},
		},
		{
			id: "audit",
			doc: discovery.Document{
				DiscoveryVersion: "0.1", Name: "Audit Log Viewer", Version: "0.1.0",
				UIMode: discovery.UIModeMounted, Entry: coreAppEntry("audit", devURL),
				Nav: []discovery.NavItem{
					{Category: "Admin", Label: "Audit Log", Path: "/", RequiredPermission: "/audit/*", Order: 30, Icon: "scroll-text"},
				},
				Routes: []discovery.Route{
					{Path: "/ui/*", Methods: []string{"GET"}, Requires: strPtr("/audit/*")},
					{Path: "/*", Methods: []string{"GET"}, Requires: strPtr("/audit/*")},
				},
				Health: &discovery.Health{Path: "/healthz"},
			},
			perm: discovery.PermissionsCatalog{Categories: []discovery.PermissionCategory{
				{Category: "Routes", Path: "/audit", Label: "Audit Log", Children: []discovery.PermissionNode{
					{Path: "/audit/*", Label: "View Audit Log"},
				}},
			}},
		},
		{
			id: "apidocs",
			doc: discovery.Document{
				DiscoveryVersion: "0.1", Name: "API Docs", Version: "0.1.0",
				UIMode: discovery.UIModeMounted, Entry: coreAppEntry("apidocs", devURL),
				Nav: []discovery.NavItem{
					{Category: "Admin", Label: "API Docs", Path: "/", Order: 40, Icon: "file-code"},
				},
				Routes: []discovery.Route{
					{Path: "/ui/*", Methods: []string{"GET"}, Requires: strPtr("/apidocs/*")},
					{Path: "/*", Methods: []string{"GET"}, Requires: strPtr("/apidocs/*")},
				},
				Health: &discovery.Health{Path: "/healthz"},
			},
			perm: discovery.PermissionsCatalog{Categories: []discovery.PermissionCategory{
				{Category: "Routes", Path: "/apidocs", Label: "API Docs", Children: []discovery.PermissionNode{
					{Path: "/apidocs/*", Label: "View API Docs"},
				}},
			}},
		},
	}

	for _, d := range defs {
		docJSON, _ := json.Marshal(d.doc)
		permJSON, _ := json.Marshal(d.perm)
		existing, err := st.GetDockedApp(ctx, d.id)
		now := time.Now().UTC()
		if err == store.ErrNotFound {
			a := &store.DockedApp{
				ID: d.id, BaseURL: "core://" + d.id, DiscoveryPath: "/.well-known/gatedock",
				Core: true, Enabled: true, DiscoveryJSON: string(docJSON), PermissionsJSON: string(permJSON),
				Healthy: true, LastDiscoveryAt: &now,
			}
			if err := st.CreateDockedApp(ctx, a); err != nil {
				return nil, err
			}
			continue
		}
		if err != nil {
			return nil, err
		}
		existing.DiscoveryJSON = string(docJSON)
		existing.PermissionsJSON = string(permJSON)
		existing.Core = true
		existing.Healthy = true
		existing.LastDiscoveryAt = &now
		if err := st.UpdateDockedApp(ctx, existing); err != nil {
			return nil, err
		}
	}
	return handlers, nil
}

func strPtr(s string) *string { return &s }

// coreAppEntry is the discovery module URL for one Core Docked App.
// Production uses the embedded bundle path; local HMR uses the Vite source entry.
func coreAppEntry(id, devURL string) string {
	if devURL == "" {
		return "/ui/" + id + ".js"
	}
	return devURL + "/src/" + id + "/entry.tsx"
}

// serveCoreApp serves /healthz and the mounted ESM bundle for one Core Docked App.
func serveCoreApp(app string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/healthz") {
			w.Write([]byte("ok"))
			return
		}
		bundle := app + ".js"
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		// MountedApp imports /apps/<id>/ui/<id>.js. Also accept /<id>.js.
		path := r.URL.Path
		if path != "/ui/"+bundle && path != "/"+bundle && path != "/" {
			http.NotFound(w, r)
			return
		}
		data, err := fs.ReadFile(uiFS, "ui/"+bundle)
		if err != nil {
			http.Error(w, "core app bundle missing; build web/core-apps", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Cache-Control", "no-cache")
		if r.Method == http.MethodHead {
			return
		}
		_, _ = w.Write(data)
	})
}
