package gateway

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/gatedock/gatedock/internal/auth"
	"github.com/gatedock/gatedock/internal/iam"
	"github.com/gatedock/gatedock/internal/store"
)

const maxPrefValueBytes = 32 << 10

var prefKeyRE = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,127}$`)

func (s *Server) handleMePreferences(w http.ResponseWriter, r *http.Request) {
	id := auth.FromContext(r.Context())
	if id == nil || id.CallerType == store.CallerService {
		http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
		return
	}
	anonymous := id.UserID == "" || iam.IsAnonymousCaller(id.CallerType)
	if anonymous && r.Method != http.MethodGet {
		http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
		return
	}
	rest := strings.TrimPrefix(r.URL.Path, "/api/me/preferences/")
	rest = strings.Trim(rest, "/")
	if rest == "" {
		http.Error(w, `{"error":"namespace required"}`, http.StatusBadRequest)
		return
	}
	parts := strings.Split(rest, "/")
	if len(parts) > 2 {
		http.Error(w, `{"error":"invalid path"}`, http.StatusBadRequest)
		return
	}
	namespace := parts[0]
	if !prefKeyRE.MatchString(namespace) {
		http.Error(w, `{"error":"invalid namespace"}`, http.StatusBadRequest)
		return
	}
	if len(parts) == 1 {
		if r.Method != http.MethodGet {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		if anonymous {
			writeJSON(w, map[string]any{"preferences": []store.UserPreference{}})
			return
		}
		prefs, err := s.Store.ListUserPreferences(r.Context(), id.UserID, namespace)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		writeJSON(w, map[string]any{"preferences": prefs})
		return
	}
	key := parts[1]
	if !prefKeyRE.MatchString(key) {
		http.Error(w, `{"error":"invalid key"}`, http.StatusBadRequest)
		return
	}
	switch r.Method {
	case http.MethodGet:
		if anonymous {
			http.Error(w, `{"error":"not found"}`, http.StatusNotFound)
			return
		}
		pref, err := s.Store.GetUserPreference(r.Context(), id.UserID, namespace, key)
		if errors.Is(err, store.ErrNotFound) {
			http.Error(w, `{"error":"not found"}`, http.StatusNotFound)
			return
		}
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		writeJSON(w, pref)
	case http.MethodPut:
		r.Body = http.MaxBytesReader(w, r.Body, maxPrefValueBytes+512)
		raw, err := io.ReadAll(r.Body)
		if err != nil {
			http.Error(w, `{"error":"value too large"}`, http.StatusRequestEntityTooLarge)
			return
		}
		value, err := parsePrefValue(raw)
		if err != nil {
			http.Error(w, `{"error":"invalid JSON"}`, http.StatusBadRequest)
			return
		}
		if len(value) > maxPrefValueBytes {
			http.Error(w, `{"error":"value too large"}`, http.StatusRequestEntityTooLarge)
			return
		}
		if err := s.Store.PutUserPreference(r.Context(), id.UserID, namespace, key, value); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		s.auditConsole(r, "preferences.update", "updated preference "+quotedAuditRef("", namespace+"/"+key, ""), map[string]any{
			"namespace": namespace, "key": key,
		})
		pref, err := s.Store.GetUserPreference(r.Context(), id.UserID, namespace, key)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		writeJSON(w, pref)
	case http.MethodDelete:
		if err := s.Store.DeleteUserPreference(r.Context(), id.UserID, namespace, key); err != nil {
			if errors.Is(err, store.ErrNotFound) {
				http.Error(w, `{"error":"not found"}`, http.StatusNotFound)
				return
			}
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		s.auditConsole(r, "preferences.update", "deleted preference "+quotedAuditRef("", namespace+"/"+key, ""), map[string]any{
			"namespace": namespace, "key": key,
		})
		w.WriteHeader(http.StatusNoContent)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func parsePrefValue(raw []byte) (json.RawMessage, error) {
	raw = bytesTrimSpace(raw)
	if len(raw) == 0 || !json.Valid(raw) || !utf8.Valid(raw) {
		return nil, errors.New("invalid JSON")
	}
	return json.RawMessage(raw), nil
}

func bytesTrimSpace(b []byte) []byte {
	return []byte(strings.TrimSpace(string(b)))
}
