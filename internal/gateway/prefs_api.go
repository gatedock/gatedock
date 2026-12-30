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

func (s *Server) handleMePrefs(w http.ResponseWriter, r *http.Request) {
	id := auth.FromContext(r.Context())
	if id == nil || id.UserID == "" || id.CallerType == store.CallerService || iam.IsAnonymousCaller(id.CallerType) {
		http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
		return
	}
	key := strings.TrimPrefix(r.URL.Path, "/api/me/prefs/")
	if key == "" || strings.Contains(key, "/") || !prefKeyRE.MatchString(key) {
		http.Error(w, `{"error":"invalid key"}`, http.StatusBadRequest)
		return
	}
	switch r.Method {
	case http.MethodGet:
		pref, err := s.Store.GetUserPref(r.Context(), id.UserID, key)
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
		if err := s.Store.PutUserPref(r.Context(), id.UserID, key, value); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		s.auditConsole(r, "prefs.update", "updated pref "+quotedAuditRef("", key, ""), map[string]any{"key": key})
		pref, err := s.Store.GetUserPref(r.Context(), id.UserID, key)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		writeJSON(w, pref)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func parsePrefValue(raw []byte) (json.RawMessage, error) {
	raw = bytesTrimSpace(raw)
	if len(raw) == 0 || !json.Valid(raw) || !utf8.Valid(raw) {
		return nil, errors.New("invalid JSON")
	}
	var wrap struct {
		Value json.RawMessage `json:"value"`
	}
	if err := json.Unmarshal(raw, &wrap); err == nil && len(wrap.Value) > 0 {
		if !json.Valid(wrap.Value) {
			return nil, errors.New("invalid JSON")
		}
		return wrap.Value, nil
	}
	return json.RawMessage(raw), nil
}

func bytesTrimSpace(b []byte) []byte {
	return []byte(strings.TrimSpace(string(b)))
}
