package gateway

import (
	"net/http"
	"strings"

	"github.com/gatedock/gatedock/internal/iam"
)

// MountCoreHandlers installs Core Docked App handlers and wraps iam, inventory,
// and audit so each one serves UI/health routes plus its /api/* admin API.
func (s *Server) MountCoreHandlers(handlers map[string]http.Handler) {
	if s.CoreHandlers == nil {
		s.CoreHandlers = map[string]http.Handler{}
	}
	for id, h := range handlers {
		s.CoreHandlers[id] = s.withCoreAPI(id, h)
	}
}

// withCoreAPI sends /api/* to the Core Docked App admin mux and everything
// else (bundle, healthz) to the UI handler. Identity is already on r.Context()
// from handleApps.
func (s *Server) withCoreAPI(appID string, ui http.Handler) http.Handler {
	api := s.coreAPIMux(appID)
	if api == nil {
		return ui
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api" || strings.HasPrefix(r.URL.Path, "/api/") {
			api.ServeHTTP(w, r)
			return
		}
		if ui != nil {
			ui.ServeHTTP(w, r)
			return
		}
		http.NotFound(w, r)
	})
}

func (s *Server) coreAPIMux(appID string) http.Handler {
	switch appID {
	case "iam":
		return s.iamAPIMux()
	case "inventory":
		return s.inventoryAPIMux()
	case "audit":
		return s.auditAPIMux()
	default:
		return nil
	}
}

func (s *Server) iamAPIMux() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/principals", s.handleAdminPrincipals)
	mux.HandleFunc("/api/users", s.handleAdminUsers)
	mux.HandleFunc("/api/users/", s.handleAdminUser)
	mux.HandleFunc("/api/groups", s.handleAdminGroups)
	mux.HandleFunc("/api/groups/", s.handleAdminGroup)
	mux.HandleFunc("/api/roles", s.handleAdminRoles)
	mux.HandleFunc("/api/roles/", s.handleAdminRole)
	mux.HandleFunc("/api/grants", s.handleAdminGrants)
	mux.HandleFunc("/api/explain", s.handleIAMExplain)
	mux.HandleFunc("/api/service-accounts", s.handleServiceAccounts)
	mux.HandleFunc("/api/service-accounts/", s.handleServiceAccount)
	mux.HandleFunc("/api/apps/", s.handleIAMApp)
	mux.HandleFunc("/api/tokens", s.handleAdminTokens)
	mux.HandleFunc("/api/tokens/", s.handleAdminToken)
	mux.HandleFunc("/api/permissions", s.handlePermissionCatalog)
	mux.HandleFunc("/api/permissions/holders", s.handlePermissionHolders)
	mux.HandleFunc("/api/permissions/", s.handlePermissionsCatalog)
	mux.HandleFunc("/api/assertion-keys", s.handleAssertionKeys)
	mux.HandleFunc("/api/assertion-keys/rotate", s.handleAssertionKeyRotate)
	mux.HandleFunc("/api/access", s.handleIAMAccess)
	return mux
}

func (s *Server) inventoryAPIMux() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/apps", s.handleAdminApps)
	mux.HandleFunc("/api/apps/preview", s.handleAdminAppPreview)
	mux.HandleFunc("/api/apps/", s.handleAdminApp)
	mux.HandleFunc("/api/consoles", s.handleAdminConsoles)
	mux.HandleFunc("/api/consoles/", s.handleAdminConsole)
	mux.HandleFunc("/api/nav-tags", s.handleAdminNavTags)
	return mux
}

func (s *Server) auditAPIMux() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/events", s.handleAdminAudit)
	mux.HandleFunc("/api/events/facets", s.handleAdminAuditFacets)
	mux.HandleFunc("/api/events.csv", s.handleAdminAuditCSV)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !s.requireIAM(w, r, iam.PermAuditRead) {
			return
		}
		mux.ServeHTTP(w, r)
	})
}
