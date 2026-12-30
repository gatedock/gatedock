package discovery

import (
	"encoding/json"
	"log"
	"regexp"
	"strings"
)

// NavTagPattern is the lowercase slug form used by navigation tags and Web Console nav_tags.
var NavTagPattern = regexp.MustCompile(`^[a-z][a-z0-9-]{0,62}$`)

// ValidNavTag reports whether tag is a lowercase slug.
func ValidNavTag(tag string) bool {
	return NavTagPattern.MatchString(tag)
}

func parseTagList(raw json.RawMessage, where string) (tags []string, present bool) {
	raw = bytesTrim(raw)
	if len(raw) == 0 || string(raw) == "null" {
		return nil, false
	}
	if raw[0] != '[' {
		log.Printf("discovery: %s must be an array of lowercase slugs; ignoring tags", where)
		return nil, false
	}
	var items []json.RawMessage
	if err := json.Unmarshal(raw, &items); err != nil {
		log.Printf("discovery: %s must be an array of lowercase slugs; ignoring tags", where)
		return nil, false
	}
	out := make([]string, 0, len(items))
	seen := map[string]bool{}
	for i, item := range items {
		item = bytesTrim(item)
		if len(item) == 0 || item[0] != '"' {
			log.Printf("discovery: %s[%d] is not a string; dropping tag", where, i)
			continue
		}
		var tag string
		if err := json.Unmarshal(item, &tag); err != nil {
			log.Printf("discovery: %s[%d] is not a string; dropping tag", where, i)
			continue
		}
		tag = strings.TrimSpace(tag)
		if !ValidNavTag(tag) {
			log.Printf("discovery: %s[%d] %q is not a lowercase slug; dropping tag", where, i, tag)
			continue
		}
		if seen[tag] {
			continue
		}
		seen[tag] = true
		out = append(out, tag)
	}
	return out, true
}

func (n NavItem) tagsOverridden() bool {
	return n.tagsSet || n.Tags != nil
}

func applyNavTags(doc *Document) {
	if doc == nil {
		return
	}
	defaults := doc.Tags
	for i := range doc.Navigation {
		if doc.Navigation[i].tagsOverridden() {
			if doc.Navigation[i].Tags == nil {
				doc.Navigation[i].Tags = []string{}
			}
			continue
		}
		if len(defaults) == 0 {
			continue
		}
		doc.Navigation[i].Tags = append([]string{}, defaults...)
	}
	doc.Nav = doc.Navigation
}

// ResolvedNavTags returns the tags that apply to a navigation entry after inheritance.
func ResolvedNavTags(doc *Document, item NavItem) []string {
	if item.tagsOverridden() {
		if item.Tags == nil {
			return []string{}
		}
		return item.Tags
	}
	if doc != nil && len(doc.Tags) > 0 {
		return doc.Tags
	}
	return nil
}

// UnmarshalJSON accepts navigation tags as an optional array and records whether
// the entry set tags itself so an empty list can override document defaults.
func (n *NavItem) UnmarshalJSON(data []byte) error {
	type navItemJSON struct {
		Category           string          `json:"category"`
		Label              string          `json:"label"`
		Path               string          `json:"path,omitempty"`
		Menu               string          `json:"menu,omitempty"`
		RequiredPermission string          `json:"requiredPermission,omitempty"`
		UIMode             string          `json:"uiMode,omitempty"`
		Order              int             `json:"order,omitempty"`
		Icon               string          `json:"icon,omitempty"`
		Tags               json.RawMessage `json:"tags"`
	}
	var raw navItemJSON
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	n.Category = raw.Category
	n.Label = raw.Label
	n.Path = raw.Path
	n.Menu = raw.Menu
	n.RequiredPermission = raw.RequiredPermission
	n.UIMode = raw.UIMode
	n.Order = raw.Order
	n.Icon = raw.Icon
	tags, present := parseTagList(raw.Tags, "navigation tags")
	n.Tags = tags
	n.tagsSet = present
	if present && n.Tags == nil {
		n.Tags = []string{}
	}
	return nil
}

// MarshalJSON writes an explicit empty tags array when the entry overrode defaults.
func (n NavItem) MarshalJSON() ([]byte, error) {
	type navItemJSON struct {
		Category           string   `json:"category"`
		Label              string   `json:"label"`
		Path               string   `json:"path,omitempty"`
		Menu               string   `json:"menu,omitempty"`
		RequiredPermission string   `json:"requiredPermission,omitempty"`
		UIMode             string   `json:"uiMode,omitempty"`
		Order              int      `json:"order,omitempty"`
		Icon               string   `json:"icon,omitempty"`
		Tags               []string `json:"tags,omitempty"`
	}
	out := navItemJSON{
		Category: n.Category, Label: n.Label, Path: n.Path, Menu: n.Menu,
		RequiredPermission: n.RequiredPermission, UIMode: n.UIMode, Order: n.Order, Icon: n.Icon,
		Tags: n.Tags,
	}
	if n.tagsSet && len(n.Tags) == 0 {
		b, err := json.Marshal(out)
		if err != nil {
			return nil, err
		}
		var obj map[string]any
		if err := json.Unmarshal(b, &obj); err != nil {
			return nil, err
		}
		obj["tags"] = []string{}
		return json.Marshal(obj)
	}
	return json.Marshal(out)
}

func hasAnyTag(have, want []string) bool {
	if len(have) == 0 || len(want) == 0 {
		return false
	}
	set := map[string]bool{}
	for _, t := range have {
		set[t] = true
	}
	for _, t := range want {
		if set[t] {
			return true
		}
	}
	return false
}

// FilterNavByTags keeps Pages that carry at least one listed tag.
// An empty tag list means no extra filter. Sub-menus with no remaining Pages stay hidden.
func FilterNavByTags(items []MergedNavItem, tags []string) []MergedNavItem {
	if len(tags) == 0 {
		return items
	}
	filtered := make([]MergedNavItem, 0, len(items))
	for _, it := range items {
		if it.IsMenu() || hasAnyTag(it.Tags, tags) {
			filtered = append(filtered, it)
		}
	}
	return FilterVisibleNav(filtered, nil)
}

// CollectNavTags returns distinct resolved tags from discovered Docked Apps.
func CollectNavTags(apps []AppSnapshot) []string {
	seen := map[string]bool{}
	var out []string
	add := func(tags []string) {
		for _, tag := range tags {
			if ValidNavTag(tag) && !seen[tag] {
				seen[tag] = true
				out = append(out, tag)
			}
		}
	}
	for _, app := range apps {
		if app.Doc == nil {
			continue
		}
		add(app.Doc.Tags)
		for _, item := range app.Doc.Pages() {
			add(ResolvedNavTags(app.Doc, item))
		}
	}
	for i := 0; i < len(out); i++ {
		for j := i + 1; j < len(out); j++ {
			if out[j] < out[i] {
				out[i], out[j] = out[j], out[i]
			}
		}
	}
	if out == nil {
		out = []string{}
	}
	return out
}
