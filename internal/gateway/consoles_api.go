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
	ScriptModule   string   `json:"script_module"`
	Stylesheet     string   `json:"stylesheet"`
	Enabled        *bool    `json:"enabled"`
	NavTagsInclude []string `json:"nav_tags_include"`
	NavTagsExclude []string `json:"nav_tags_exclude"`
	AllowAnonymous *bool    `json:"allow_anonymous"`
	DefaultApp     string   `json:"default_app"`
	DirectPaths    []string `json:"direct_paths"`
}

type webConsolePatch struct {
	DisplayName    *string  `json:"display_name"`
	Prefix         *string  `json:"prefix"`
	ScriptModule   *string  `json:"script_module"`
	Stylesheet     *string  `json:"stylesheet"`
	Enabled        *bool    `json:"enabled"`
	NavTagsInclude []string `json:"nav_tags_include"`
	NavTagsExclude []string `json:"nav_tags_exclude"`
	AllowAnonymous *bool    `json:"allow_anonymous"`
	DefaultApp     *string  `json:"default_app"`
	DirectPaths    []string `json:"direct_paths"`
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
			http.Error(w, `{"error":"cannot delete the built-in Web Console"}`, http.StatusBadRequest)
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
		return nil, errString("Console ID default is reserved for the built-in Web Console")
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
	scriptModule := strings.TrimSpace(body.ScriptModule)
	if err := ValidateConsoleAssetPath(scriptModule, true); err != nil {
		return nil, err
	}
	stylesheet := strings.TrimSpace(body.Stylesheet)
	if err := ValidateConsoleAssetPath(stylesheet, true); err != nil {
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
	include, exclude, err := cleanConsoleNavTags(body.NavTagsInclude, body.NavTagsExclude)
	if err != nil {
		return nil, err
	}
	defaultApp, err := s.cleanDefaultApp(r, body.DefaultApp)
	if err != nil {
		return nil, err
	}
	directPaths, err := cleanDirectPaths(body.DirectPaths)
	if err != nil {
		return nil, err
	}
	return &store.WebConsole{
		ID: id, DisplayName: name, Prefix: prefix, ScriptModule: scriptModule, Stylesheet: stylesheet,
		Enabled: enabled, NavTagsInclude: include, NavTagsExclude: exclude, AllowAnonymous: allow,
		DefaultApp: defaultApp, DirectPaths: directPaths,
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
	if body.ScriptModule != nil {
		scriptModule := strings.TrimSpace(*body.ScriptModule)
		if err := ValidateConsoleAssetPath(scriptModule, true); err != nil {
			return err
		}
		c.ScriptModule = scriptModule
	}
	if body.Stylesheet != nil {
		stylesheet := strings.TrimSpace(*body.Stylesheet)
		if err := ValidateConsoleAssetPath(stylesheet, true); err != nil {
			return err
		}
		c.Stylesheet = stylesheet
	}
	if body.Enabled != nil {
		c.Enabled = *body.Enabled
	}
	if body.AllowAnonymous != nil {
		c.AllowAnonymous = *body.AllowAnonymous
	}
	if body.NavTagsInclude != nil || body.NavTagsExclude != nil {
		include := c.NavTagsInclude
		exclude := c.NavTagsExclude
		if body.NavTagsInclude != nil {
			include = body.NavTagsInclude
		}
		if body.NavTagsExclude != nil {
			exclude = body.NavTagsExclude
		}
		include, exclude, err := cleanConsoleNavTags(include, exclude)
		if err != nil {
			return err
		}
		c.NavTagsInclude = include
		c.NavTagsExclude = exclude
	}
	if body.DefaultApp != nil {
		defaultApp, err := s.cleanDefaultApp(r, *body.DefaultApp)
		if err != nil {
			return err
		}
		c.DefaultApp = defaultApp
	}
	if body.DirectPaths != nil {
		directPaths, err := cleanDirectPaths(body.DirectPaths)
		if err != nil {
			return err
		}
		c.DirectPaths = directPaths
	}
	return nil
}

func (s *Server) cleanDefaultApp(r *http.Request, raw string) (string, error) {
	id := strings.TrimSpace(raw)
	if id == "" {
		return "", nil
	}
	if err := ValidateConsoleID(id); err != nil {
		return "", errString("default_app must be a Docked App id")
	}
	if s.Store != nil {
		if _, err := s.Store.GetDockedApp(r.Context(), id); err != nil {
			return "", errString("default_app must be a registered Docked App")
		}
	}
	return id, nil
}

func cleanDirectPaths(paths []string) ([]string, error) {
	out := make([]string, 0, len(paths))
	seen := map[string]bool{}
	for _, raw := range paths {
		p := strings.TrimSpace(raw)
		if p == "" || seen[p] {
			continue
		}
		if strings.Contains(p, "..") || strings.ContainsAny(p, "?#\\") || len(p) > 256 {
			return nil, errString("direct_paths entries must be path patterns")
		}
		seen[p] = true
		out = append(out, p)
	}
	return out, nil
}

func cleanConsoleNavTags(include, exclude []string) ([]string, []string, error) {
	include, err := cleanNavTags(include, "nav_tags_include")
	if err != nil {
		return nil, nil, err
	}
	exclude, err = cleanNavTags(exclude, "nav_tags_exclude")
	if err != nil {
		return nil, nil, err
	}
	seen := map[string]bool{}
	for _, tag := range include {
		seen[tag] = true
	}
	for _, tag := range exclude {
		if seen[tag] {
			return nil, nil, errString("a tag cannot be in both nav_tags_include and nav_tags_exclude")
		}
	}
	return include, exclude, nil
}

func cleanNavTags(tags []string, field string) ([]string, error) {
	out := make([]string, 0, len(tags))
	seen := map[string]bool{}
	for _, tag := range tags {
		tag = strings.TrimSpace(tag)
		if tag == "" || seen[tag] {
			continue
		}
		if !discovery.ValidNavTag(tag) {
			return nil, errString(field + " must be lowercase slugs")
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
