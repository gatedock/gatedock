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
		id    string
		doc   discovery.Document
		label string
		leaf  string
	}{
		{
			id: "iam",
			doc: discovery.Document{
				DiscoveryVersion: "0.5", Name: "IAM Admin", Version: "0.1.0",
				DefaultUIMode: discovery.UIModeMounted, Entry: coreAppEntry("iam", devURL),
				Navigation: []discovery.NavItem{
					{Category: "Admin", Label: "Users & Permissions", Path: "/", RequiredPermission: "/Routes/{app-id}/Admin", Order: 10, Icon: "users"},
				},
				Routes: []discovery.Route{
					{Path: "/ui/*", Methods: []string{"GET"}, Requires: strPtr("/Routes/{app-id}/Admin")},
					{Path: "/*", Methods: []string{"GET", "POST", "PUT", "PATCH", "DELETE"}, Requires: strPtr("/Routes/{app-id}/Admin")},
				},
				Health:    "/healthz",
				HealthURL: "/healthz",
			},
			label: "IAM Admin",
			leaf:  "/Routes/{app-id}/Admin",
		},
		{
			id: "inventory",
			doc: discovery.Document{
				DiscoveryVersion: "0.5", Name: "App Inventory", Version: "0.1.0",
				DefaultUIMode: discovery.UIModeMounted, Entry: coreAppEntry("inventory", devURL),
				Navigation: []discovery.NavItem{
					{Category: "Admin", Label: "Docked Apps", Path: "/", RequiredPermission: "/Routes/{app-id}/Admin", Order: 20, Icon: "boxes"},
				},
				Routes: []discovery.Route{
					{Path: "/ui/*", Methods: []string{"GET"}, Requires: strPtr("/Routes/{app-id}/Admin")},
					{Path: "/*", Methods: []string{"GET", "POST", "PUT", "PATCH", "DELETE"}, Requires: strPtr("/Routes/{app-id}/Admin")},
				},
				Health:    "/healthz",
				HealthURL: "/healthz",
			},
			label: "App Inventory",
			leaf:  "/Routes/{app-id}/Admin",
		},
		{
			id: "audit",
			doc: discovery.Document{
				DiscoveryVersion: "0.5", Name: "Audit Log Viewer", Version: "0.1.0",
				DefaultUIMode: discovery.UIModeMounted, Entry: coreAppEntry("audit", devURL),
				Navigation: []discovery.NavItem{
					{Category: "Admin", Label: "Audit Log", Path: "/", RequiredPermission: "/Routes/{app-id}/Admin", Order: 30, Icon: "scroll-text"},
				},
				Routes: []discovery.Route{
					{Path: "/ui/*", Methods: []string{"GET"}, Requires: strPtr("/Routes/{app-id}/Admin")},
					{Path: "/*", Methods: []string{"GET"}, Requires: strPtr("/Routes/{app-id}/Admin")},
				},
				Health:    "/healthz",
				HealthURL: "/healthz",
			},
			label: "Audit Log",
			leaf:  "/Routes/{app-id}/Admin",
		},
		{
			id: "apidocs",
			doc: discovery.Document{
				DiscoveryVersion: "0.5", Name: "API Docs", Version: "0.1.0",
				DefaultUIMode: discovery.UIModeMounted, Entry: coreAppEntry("apidocs", devURL),
				Navigation: []discovery.NavItem{
					{Category: "Admin", Label: "API Docs", Path: "/", Order: 40, Icon: "file-code"},
				},
				Routes: []discovery.Route{
					{Path: "/ui/*", Methods: []string{"GET"}, Requires: strPtr("/Routes/{app-id}/Admin")},
					{Path: "/*", Methods: []string{"GET"}, Requires: strPtr("/Routes/{app-id}/Admin")},
				},
				Health:    "/healthz",
				HealthURL: "/healthz",
			},
			label: "API Docs",
			leaf:  "/Routes/{app-id}/Admin",
		},
	}

	for _, d := range defs {
		doc := d.doc
		doc.Permissions = []discovery.PermissionLeaf{{Path: d.leaf, Label: d.label}}
		doc.Roles = []discovery.AppRole{}
		if err := expandCoreDocument(&doc, d.id); err != nil {
			return nil, err
		}
		docJSON, _ := json.Marshal(doc)
		permJSON, _ := json.Marshal(doc.Permissions)
		providesJSON, _ := json.Marshal(doc.Provides)
		requiresJSON, _ := json.Marshal(doc.Requires)
		packagesJSON, _ := json.Marshal(doc.Packages)
		existing, err := st.GetDockedApp(ctx, d.id)
		now := time.Now().UTC()
		if err == store.ErrNotFound {
			a := &store.DockedApp{
				ID: d.id, BaseURL: "core://" + d.id, DiscoveryPath: discovery.WellKnownMetadataPath,
				Core: true, Enabled: true, DiscoveryJSON: string(docJSON), PermissionsJSON: string(permJSON),
				AppVersion: doc.Version, DefaultUIMode: doc.DefaultUIMode,
				ProvidesJSON: string(providesJSON), RequiresJSON: string(requiresJSON), PackagesJSON: string(packagesJSON),
				HealthURL: doc.HealthURL, Healthy: true, LastDiscoveryAt: &now,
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
		existing.AppVersion = doc.Version
		existing.DefaultUIMode = doc.DefaultUIMode
		existing.ProvidesJSON = string(providesJSON)
		existing.RequiresJSON = string(requiresJSON)
		existing.PackagesJSON = string(packagesJSON)
		existing.HealthURL = doc.HealthURL
		existing.DiscoveryPath = discovery.WellKnownMetadataPath
		if err := st.UpdateDockedApp(ctx, existing); err != nil {
			return nil, err
		}
	}
	return handlers, nil
}

func expandCoreDocument(doc *discovery.Document, appID string) error {
	parsed, err := discovery.ParseDocument(mustJSON(doc))
	if err != nil {
		return err
	}
	*doc = *parsed
	for i := range doc.Navigation {
		exp, err := discovery.ExpandAppID(doc.Navigation[i].RequiredPermission, appID)
		if err != nil {
			return err
		}
		doc.Navigation[i].RequiredPermission = exp
	}
	doc.Nav = doc.Navigation
	for i := range doc.Routes {
		if doc.Routes[i].Requires == nil {
			continue
		}
		exp, err := discovery.ExpandAppID(*doc.Routes[i].Requires, appID)
		if err != nil {
			return err
		}
		doc.Routes[i].Requires = &exp
	}
	for i := range doc.Permissions {
		exp, err := discovery.ExpandAppID(doc.Permissions[i].Path, appID)
		if err != nil {
			return err
		}
		doc.Permissions[i].Path = exp
	}
	doc.UIMode = doc.DefaultUIMode
	return nil
}

func mustJSON(v any) []byte {
	b, _ := json.Marshal(v)
	return b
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
