package discovery

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"unicode"
)

// Capability is one provided capability type plus optional free-form metadata.
// The Gateway stores and returns Metadata without interpreting it.
type Capability struct {
	Type     string          `json:"type"`
	Metadata json.RawMessage `json:"metadata,omitempty"`
}

// MarshalJSON writes a capability as a type string when metadata is omitted.
func (c Capability) MarshalJSON() ([]byte, error) {
	if len(bytesTrim(c.Metadata)) == 0 || string(bytesTrim(c.Metadata)) == "null" {
		return json.Marshal(c.Type)
	}
	type out struct {
		Type     string          `json:"type"`
		Metadata json.RawMessage `json:"metadata"`
	}
	return json.Marshal(out{Type: c.Type, Metadata: c.Metadata})
}

// UnmarshalJSON accepts a type string or a {type, metadata} object.
func (c *Capability) UnmarshalJSON(data []byte) error {
	data = bytesTrim(data)
	if len(data) == 0 || string(data) == "null" {
		return errInvalid("capability entry is empty")
	}
	if data[0] == '"' {
		var typ string
		if err := json.Unmarshal(data, &typ); err != nil {
			return err
		}
		c.Type = strings.TrimSpace(typ)
		c.Metadata = nil
		return validateCapabilityType(c.Type)
	}
	if data[0] != '{' {
		return errInvalid("capability entry must be a type string or object")
	}
	var obj struct {
		Type     string          `json:"type"`
		Metadata json.RawMessage `json:"metadata"`
	}
	if err := json.Unmarshal(data, &obj); err != nil {
		return errInvalid("capability object must contain type")
	}
	c.Type = strings.TrimSpace(obj.Type)
	if err := validateCapabilityType(c.Type); err != nil {
		return err
	}
	meta := bytesTrim(obj.Metadata)
	if len(meta) == 0 || string(meta) == "null" {
		c.Metadata = nil
		return nil
	}
	if !json.Valid(meta) {
		return errInvalidf("capability %q metadata is not valid JSON", c.Type)
	}
	c.Metadata = append(json.RawMessage(nil), meta...)
	return nil
}

// Requirement is one hard app-to-app dependency on a capability type.
type Requirement struct {
	Capability string `json:"capability,omitempty"`
	Reason     string `json:"reason,omitempty"`
}

// MarshalJSON writes a requirement as a type string when reason is omitted.
func (r Requirement) MarshalJSON() ([]byte, error) {
	if strings.TrimSpace(r.Reason) == "" {
		return json.Marshal(r.Capability)
	}
	type out struct {
		Capability string `json:"capability"`
		Reason     string `json:"reason"`
	}
	return json.Marshal(out{Capability: r.Capability, Reason: r.Reason})
}

// UnmarshalJSON accepts a capability type string or a {capability, reason} object.
func (r *Requirement) UnmarshalJSON(data []byte) error {
	data = bytesTrim(data)
	if len(data) == 0 || string(data) == "null" {
		return errInvalid("requires entry is empty")
	}
	if data[0] == '"' {
		var typ string
		if err := json.Unmarshal(data, &typ); err != nil {
			return err
		}
		r.Capability = strings.TrimSpace(typ)
		r.Reason = ""
		return validateCapabilityType(r.Capability)
	}
	if data[0] != '{' {
		return errInvalid("requires entry must be a capability type string or object")
	}
	var obj struct {
		Capability string `json:"capability"`
		App        string `json:"app"`
		Optional   *bool  `json:"optional"`
		Reason     string `json:"reason"`
	}
	if err := json.Unmarshal(data, &obj); err != nil {
		return errInvalid("requires object must contain capability")
	}
	if strings.TrimSpace(obj.App) != "" && strings.TrimSpace(obj.Capability) == "" {
		return errInvalid("requires entries name a capability type, not an App ID")
	}
	r.Capability = strings.TrimSpace(obj.Capability)
	r.Reason = strings.TrimSpace(obj.Reason)
	return validateCapabilityType(r.Capability)
}

func validateCapabilityType(typ string) error {
	typ = strings.TrimSpace(typ)
	if typ == "" {
		return errInvalid("capability type is required")
	}
	if len(typ) > 64 {
		return errInvalidf("capability type %q is longer than 64 characters", typ)
	}
	for i, r := range typ {
		if i == 0 {
			if r < 'a' || r > 'z' {
				return errInvalidf("capability type %q must start with a lowercase letter", typ)
			}
			continue
		}
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '-' || r == '.' {
			continue
		}
		if unicode.IsUpper(r) {
			return errInvalidf("capability type %q must be lowercase", typ)
		}
		return errInvalidf("capability type %q must be a lowercase slug such as object-store", typ)
	}
	return nil
}

// CapabilityTypes returns the type names from a provides list.
func CapabilityTypes(provides []Capability) []string {
	out := make([]string, 0, len(provides))
	seen := map[string]bool{}
	for _, c := range provides {
		if c.Type == "" || seen[c.Type] {
			continue
		}
		seen[c.Type] = true
		out = append(out, c.Type)
	}
	return out
}

// RequirementTypes returns the capability types from a requires list.
func RequirementTypes(requires []Requirement) []string {
	out := make([]string, 0, len(requires))
	seen := map[string]bool{}
	for _, r := range requires {
		if r.Capability == "" || seen[r.Capability] {
			continue
		}
		seen[r.Capability] = true
		out = append(out, r.Capability)
	}
	return out
}

func providesType(provides []Capability, typ string) (Capability, bool) {
	for _, c := range provides {
		if c.Type == typ {
			return c, true
		}
	}
	return Capability{}, false
}

// AppCapabilityState is the inventory view used to resolve providers and dependents.
type AppCapabilityState struct {
	ID       string
	Enabled  bool
	Healthy  bool
	Provides []Capability
	Requires []Requirement
}

// ProviderConflictError is returned when enabling a second provider for a
// Gateway-fronted capability type that allows only one enabled provider.
type ProviderConflictError struct {
	Type     string
	Existing string
	AppID    string
}

func (e ProviderConflictError) Error() string {
	return fmt.Sprintf("capability %q is already provided by enabled Docked App %q; disable that provider before enabling %q", e.Type, e.Existing, e.AppID)
}

// EnabledProviderConflict reports whether appID providing types would collide
// with another enabled Docked App for a type in exclusive.
func EnabledProviderConflict(apps []AppCapabilityState, appID string, provides []Capability, exclusive map[string]bool) error {
	if len(exclusive) == 0 {
		return nil
	}
	enabled := map[string]string{}
	for _, app := range apps {
		if !app.Enabled || app.ID == appID {
			continue
		}
		for _, c := range app.Provides {
			if c.Type == "" || !exclusive[c.Type] {
				continue
			}
			if _, ok := enabled[c.Type]; !ok {
				enabled[c.Type] = app.ID
			}
		}
	}
	for _, c := range provides {
		if !exclusive[c.Type] {
			continue
		}
		if other, ok := enabled[c.Type]; ok {
			return ProviderConflictError{Type: c.Type, Existing: other, AppID: appID}
		}
	}
	return nil
}

// ProviderMatch is one enabled provider of a capability type.
type ProviderMatch struct {
	App AppCapabilityState
	Cap Capability
}

// LookupProviders returns every enabled provider of typ, sorted by App ID.
func LookupProviders(apps []AppCapabilityState, typ string) []ProviderMatch {
	var out []ProviderMatch
	for _, app := range apps {
		if !app.Enabled {
			continue
		}
		if cap, ok := providesType(app.Provides, typ); ok {
			out = append(out, ProviderMatch{App: app, Cap: cap})
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].App.ID < out[j].App.ID })
	return out
}

// DependentsOf returns App IDs that hard-require a capability type provided by appID.
// Every provider of a type shares the same dependents for that type.
func DependentsOf(apps []AppCapabilityState, appID string) []string {
	return dependentsForTypes(apps, appID, providedTypes(apps, appID), false)
}

// LastProviderDependents returns dependents that would lose their last enabled,
// healthy provider if appID were disabled. Empty when appID is not that last provider.
func LastProviderDependents(apps []AppCapabilityState, appID string) []string {
	var self AppCapabilityState
	found := false
	for _, app := range apps {
		if app.ID == appID {
			self = app
			found = true
			break
		}
	}
	if !found || !self.Enabled || !self.Healthy {
		return nil
	}
	var lastTypes []string
	for _, typ := range CapabilityTypes(self.Provides) {
		if !hasOtherHealthyProvider(apps, appID, typ) {
			lastTypes = append(lastTypes, typ)
		}
	}
	return dependentsForTypes(apps, appID, lastTypes, true)
}

func providedTypes(apps []AppCapabilityState, appID string) []string {
	for _, app := range apps {
		if app.ID == appID {
			return CapabilityTypes(app.Provides)
		}
	}
	return nil
}

func hasOtherHealthyProvider(apps []AppCapabilityState, appID, typ string) bool {
	for _, app := range apps {
		if app.ID == appID || !app.Enabled || !app.Healthy {
			continue
		}
		if _, ok := providesType(app.Provides, typ); ok {
			return true
		}
	}
	return false
}

func dependentsForTypes(apps []AppCapabilityState, appID string, types []string, enabledOnly bool) []string {
	if len(types) == 0 {
		return nil
	}
	want := map[string]bool{}
	for _, typ := range types {
		want[typ] = true
	}
	var out []string
	for _, app := range apps {
		if app.ID == appID {
			continue
		}
		if enabledOnly && !app.Enabled {
			continue
		}
		for _, req := range app.Requires {
			if want[req.Capability] {
				out = append(out, app.ID)
				break
			}
		}
	}
	sort.Strings(out)
	return out
}

func hasHealthyProvider(providers []AppCapabilityState) bool {
	for _, p := range providers {
		if p.Enabled && p.Healthy {
			return true
		}
	}
	return false
}

// DegradedStatus reports whether an enabled app is degraded and why.
// A hard require is met when at least one enabled, healthy provider exists.
func DegradedStatus(apps []AppCapabilityState, appID string) (bool, string) {
	var self AppCapabilityState
	found := false
	providers := map[string][]AppCapabilityState{}
	for _, app := range apps {
		if app.ID == appID {
			self = app
			found = true
		}
		for _, c := range app.Provides {
			providers[c.Type] = append(providers[c.Type], app)
		}
	}
	if !found || !self.Enabled {
		return false, ""
	}
	var reasons []string
	for _, req := range self.Requires {
		typ := req.Capability
		if typ == "" {
			continue
		}
		cands := providers[typ]
		if hasHealthyProvider(cands) {
			continue
		}
		var enabled, disabled, unhealthy []string
		for _, p := range cands {
			if p.Enabled {
				enabled = append(enabled, p.ID)
				if !p.Healthy {
					unhealthy = append(unhealthy, p.ID)
				}
			} else {
				disabled = append(disabled, p.ID)
			}
		}
		switch {
		case len(cands) == 0:
			reasons = append(reasons, fmt.Sprintf("required capability %q is missing", typ))
		case len(enabled) == 0:
			sort.Strings(disabled)
			reasons = append(reasons, fmt.Sprintf("required capability %q has no enabled provider", typ))
		default:
			sort.Strings(unhealthy)
			reasons = append(reasons, fmt.Sprintf("required capability %q has no healthy provider", typ))
		}
	}
	if len(reasons) == 0 {
		return false, ""
	}
	return true, strings.Join(reasons, "; ")
}

// RefreshOrder sorts Docked Apps so providers are refreshed before dependents.
func RefreshOrder(apps []AppCapabilityState) []string {
	ids := make([]string, 0, len(apps))
	byID := map[string]AppCapabilityState{}
	providersOf := map[string][]string{}
	for _, app := range apps {
		ids = append(ids, app.ID)
		byID[app.ID] = app
		if !app.Enabled {
			continue
		}
		for _, c := range app.Provides {
			providersOf[c.Type] = append(providersOf[c.Type], app.ID)
		}
	}
	sort.Strings(ids)
	incoming := map[string]int{}
	edges := map[string][]string{}
	for _, id := range ids {
		incoming[id] = 0
	}
	for _, app := range apps {
		for _, req := range app.Requires {
			for _, provider := range providersOf[req.Capability] {
				if provider == "" || provider == app.ID {
					continue
				}
				edges[provider] = append(edges[provider], app.ID)
				incoming[app.ID]++
			}
		}
	}
	var ready []string
	for _, id := range ids {
		if incoming[id] == 0 {
			ready = append(ready, id)
		}
	}
	var out []string
	seen := map[string]bool{}
	for len(ready) > 0 {
		id := ready[0]
		ready = ready[1:]
		if seen[id] {
			continue
		}
		seen[id] = true
		out = append(out, id)
		next := append([]string(nil), edges[id]...)
		sort.Strings(next)
		for _, dep := range next {
			incoming[dep]--
			if incoming[dep] == 0 {
				ready = append(ready, dep)
			}
		}
		sort.Strings(ready)
	}
	for _, id := range ids {
		if !seen[id] {
			out = append(out, id)
		}
	}
	return out
}

func parseProvides(raw json.RawMessage) ([]Capability, error) {
	raw = bytesTrim(raw)
	if len(raw) == 0 || string(raw) == "null" {
		return nil, nil
	}
	var items []json.RawMessage
	if err := json.Unmarshal(raw, &items); err != nil {
		return nil, errInvalid("provides must be an array of capability types")
	}
	out := make([]Capability, 0, len(items))
	seen := map[string]bool{}
	for i, item := range items {
		var cap Capability
		if err := json.Unmarshal(item, &cap); err != nil {
			return nil, errInvalidf("provides[%d]: %s", i, err.Error())
		}
		if seen[cap.Type] {
			return nil, errInvalidf("provides[%d] duplicate capability type %q", i, cap.Type)
		}
		seen[cap.Type] = true
		out = append(out, cap)
	}
	return out, nil
}

func parseRequires(raw json.RawMessage) ([]Requirement, error) {
	raw = bytesTrim(raw)
	if len(raw) == 0 || string(raw) == "null" {
		return nil, nil
	}
	var items []json.RawMessage
	if err := json.Unmarshal(raw, &items); err != nil {
		return nil, errInvalid("requires must be an array")
	}
	out := make([]Requirement, 0, len(items))
	seen := map[string]bool{}
	for i, item := range items {
		item = bytesTrim(item)
		if len(item) == 0 {
			return nil, errInvalidf("requires[%d] is empty", i)
		}
		if item[0] == '{' {
			var peek struct {
				Optional *bool `json:"optional"`
			}
			if err := json.Unmarshal(item, &peek); err == nil && peek.Optional != nil && *peek.Optional {
				// Optional requires are not declared or tracked.
				continue
			}
		}
		var req Requirement
		if err := json.Unmarshal(item, &req); err != nil {
			return nil, errInvalidf("requires[%d]: %s", i, err.Error())
		}
		if seen[req.Capability] {
			continue
		}
		seen[req.Capability] = true
		out = append(out, req)
	}
	return out, nil
}
