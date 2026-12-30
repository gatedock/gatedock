package gateway

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/gatedock/gatedock/internal/discovery"
	"github.com/gatedock/gatedock/internal/store"
)

type webConsoleCreate struct {
	ID             string   `json:"id"`
	DisplayName    string   `json:"display_name"`
	Prefix         string   `json:"prefix"`
	Entrypoint     string   `json:"entrypoint"`
	CSS            string   `json:"css"`
	Enabled        *bool    `json:"enabled"`
	NavTags        []string `json:"nav_tags"`
	AllowAnonymous *bool    `json:"allow_anonymous"`
}

type webConsolePatch struct {
	DisplayName    *string  `json:"display_name"`
	Prefix         *string  `json:"prefix"`
	Entrypoint     *string  `json:"entrypoint"`
	CSS            *string  `json:"css"`
	Enabled        *bool    `json:"enabled"`
	NavTags        []string `json:"nav_tags"`
	AllowAnonymous *bool    `json:"allow_anonymous"`
}

func (s *Server) handleAdminConsoles(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		list, err := s.Store.ListWebConsoles(r.Context())
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		writeJSON(w, list)
	case http.MethodPost:
		var body webConsoleCreate
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			http.Error(w, "bad request", 400)
			return
		}
		c, err := s.consoleFromCreate(r, body)
		if err != nil {
			http.Error(w, `{"error":"`+jsonEscape(err.Error())+`"}`, http.StatusBadRequest)
			return
		}
		if err := s.Store.CreateWebConsole(r.Context(), c); err != nil {
			http.Error(w, `{"error":"`+jsonEscape(err.Error())+`"}`, http.StatusBadRequest)
			return
		}
		s.auditInventory(r, "console.create", "created Web Console "+quotedAuditRef("", c.DisplayName, c.ID), map[string]string{
			"console": c.ID, "prefix": c.Prefix,
		})
		created, _ := s.Store.GetWebConsole(r.Context(), c.ID)
		writeJSON(w, created)
	default:
		http.Error(w, "method not allowed", 405)
	}
}

func (s *Server) handleAdminConsole(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/api/consoles/")
	id = strings.Trim(id, "/")
	if id == "" || strings.Contains(id, "/") {
		http.NotFound(w, r)
		return
	}
	switch r.Method {
	case http.MethodGet:
		c, err := s.Store.GetWebConsole(r.Context(), id)
		if err != nil {
			http.Error(w, "not found", 404)
			return
		}
		writeJSON(w, c)
	case http.MethodPatch:
		c, err := s.Store.GetWebConsole(r.Context(), id)
		if err != nil {
			http.Error(w, "not found", 404)
			return
		}
		var body webConsolePatch
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			http.Error(w, "bad request", 400)
			return
		}
		if err := s.applyConsolePatch(r, c, body); err != nil {
			http.Error(w, `{"error":"`+jsonEscape(err.Error())+`"}`, http.StatusBadRequest)
			return
		}
		if err := s.Store.UpdateWebConsole(r.Context(), c); err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		s.auditInventory(r, "console.update", "updated Web Console "+quotedAuditRef("", c.DisplayName, c.ID), map[string]string{
			"console": c.ID, "prefix": c.Prefix,
		})
		writeJSON(w, c)
	case http.MethodDelete:
		c, err := s.Store.GetWebConsole(r.Context(), id)
		if err != nil {
			http.Error(w, "not found", 404)
			return
		}
		if c.Builtin {
			http.Error(w, `{"error":"cannot delete the built-in Console"}`, http.StatusBadRequest)
			return
		}
		if err := s.Store.DeleteWebConsole(r.Context(), id); err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		s.auditInventory(r, "console.delete", "deleted Web Console "+quotedAuditRef("", c.DisplayName, c.ID), map[string]string{
			"console": c.ID, "prefix": c.Prefix,
		})
		writeJSON(w, map[string]string{"status": "ok"})
	default:
		http.Error(w, "method not allowed", 405)
	}
}

func (s *Server) consoleFromCreate(r *http.Request, body webConsoleCreate) (*store.WebConsole, error) {
	id := strings.TrimSpace(body.ID)
	if err := ValidateConsoleID(id); err != nil {
		return nil, err
	}
	if id == store.DefaultWebConsoleID {
		return nil, errString("id default is reserved for the built-in Console")
	}
	name := strings.TrimSpace(body.DisplayName)
	if name == "" {
		return nil, errString("display_name required")
	}
	prefix := NormalizeConsolePrefix(body.Prefix)
	if err := ValidateConsolePrefix(prefix); err != nil {
		return nil, err
	}
	if err := s.prefixTaken(r, prefix, ""); err != nil {
		return nil, err
	}
	entry := strings.TrimSpace(body.Entrypoint)
	if err := ValidateConsoleAssetPath(entry, false); err != nil {
		return nil, err
	}
	css := strings.TrimSpace(body.CSS)
	if err := ValidateConsoleAssetPath(css, true); err != nil {
		return nil, err
	}
	enabled := true
	if body.Enabled != nil {
		enabled = *body.Enabled
	}
	allow := false
	if body.AllowAnonymous != nil {
		allow = *body.AllowAnonymous
	}
	tags, err := cleanNavTags(body.NavTags)
	if err != nil {
		return nil, err
	}
	return &store.WebConsole{
		ID: id, DisplayName: name, Prefix: prefix, Entrypoint: entry, CSS: css,
		Enabled: enabled, NavTags: tags, AllowAnonymous: allow,
	}, nil
}

func (s *Server) applyConsolePatch(r *http.Request, c *store.WebConsole, body webConsolePatch) error {
	if body.DisplayName != nil {
		name := strings.TrimSpace(*body.DisplayName)
		if name == "" {
			return errString("display_name required")
		}
		c.DisplayName = name
	}
	if body.Prefix != nil {
		prefix := NormalizeConsolePrefix(*body.Prefix)
		if err := ValidateConsolePrefix(prefix); err != nil {
			return err
		}
		if err := s.prefixTaken(r, prefix, c.ID); err != nil {
			return err
		}
		c.Prefix = prefix
	}
	if body.Entrypoint != nil {
		entry := strings.TrimSpace(*body.Entrypoint)
		optional := c.Builtin
		if err := ValidateConsoleAssetPath(entry, optional); err != nil {
			return err
		}
		c.Entrypoint = entry
	}
	if body.CSS != nil {
		css := strings.TrimSpace(*body.CSS)
		if err := ValidateConsoleAssetPath(css, true); err != nil {
			return err
		}
		c.CSS = css
	}
	if body.Enabled != nil {
		c.Enabled = *body.Enabled
	}
	if body.AllowAnonymous != nil {
		c.AllowAnonymous = *body.AllowAnonymous
	}
	if body.NavTags != nil {
		tags, err := cleanNavTags(body.NavTags)
		if err != nil {
			return err
		}
		c.NavTags = tags
	}
	if !c.Builtin && strings.TrimSpace(c.Entrypoint) == "" {
		return errString("entrypoint required")
	}
	return nil
}

func cleanNavTags(tags []string) ([]string, error) {
	out := make([]string, 0, len(tags))
	seen := map[string]bool{}
	for _, tag := range tags {
		tag = strings.TrimSpace(tag)
		if tag == "" || seen[tag] {
			continue
		}
		if !discovery.ValidNavTag(tag) {
			return nil, errString("nav_tags must be lowercase slugs")
		}
		seen[tag] = true
		out = append(out, tag)
	}
	return out, nil
}

func (s *Server) handleAdminNavTags(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", 405)
		return
	}
	writeJSON(w, map[string]any{"tags": discovery.CollectNavTags(s.Registry.Snapshot())})
}

type errString string

func (e errString) Error() string { return string(e) }
