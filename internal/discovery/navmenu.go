package discovery

import (
	"fmt"
	"strings"

	"github.com/gatedock/gatedock/internal/navlabel"
)

// NormalizeMenuPath trims a sub-menu navigation path and rejects empty segments.
func NormalizeMenuPath(path string) (string, error) {
	path = strings.TrimSpace(path)
	path = strings.Trim(path, "/")
	if path == "" {
		return "", errInvalid("menu path is empty")
	}
	parts := strings.Split(path, "/")
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			return "", errInvalidf("menu path %q has an empty segment", path)
		}
		out = append(out, part)
	}
	return strings.Join(out, "/"), nil
}

func parentMenuPath(path string) string {
	i := strings.LastIndexByte(path, '/')
	if i < 0 {
		return ""
	}
	return path[:i]
}

func menuKey(category, path string) string {
	return category + "\x00" + path
}

func mergeNav(apps []AppSnapshot) ([]MergedNavItem, []string) {
	var items []MergedNavItem
	menus := map[string]MergedNavItem{}
	var warnings []string

	for _, app := range apps {
		if !app.Enabled || app.Doc == nil {
			continue
		}
		defaultMode := app.Doc.EffectiveUIMode()
		for _, n := range app.Doc.Pages() {
			cat := n.Category
			if app.CategoryOverride != "" {
				cat = app.CategoryOverride
			}
			label := n.Label
			labelText := n.Label
			if app.NavLabelOverride != "" && !n.IsMenu() {
				label, labelText = navlabel.Apply(app.NavLabelOverride, n.Label)
			}
			menuPath := ""
			if strings.TrimSpace(n.Menu) != "" {
				normalized, err := NormalizeMenuPath(n.Menu)
				if err != nil {
					warnings = append(warnings, fmt.Sprintf("nav entry %s %q has invalid menu %q; falling back to category %q", app.ID, n.Label, n.Menu, cat))
				} else {
					menuPath = normalized
				}
			}
			if n.IsMenu() {
				if menuPath == "" {
					continue
				}
				key := menuKey(cat, menuPath)
				if _, exists := menus[key]; exists {
					continue
				}
				item := MergedNavItem{
					AppID: app.ID, Category: cat, Label: n.Label, LabelText: n.Label, Menu: menuPath,
					Kind: "menu", Order: n.Order, Icon: n.Icon,
					Tags: ResolvedNavTags(app.Doc, n),
					Down: !app.Healthy || app.Degraded,
				}
				menus[key] = item
				items = append(items, item)
				continue
			}
			path := n.Path
			if !strings.HasPrefix(path, "/") {
				path = "/" + path
			}
			mode := n.UIMode
			if mode == "" {
				mode = defaultMode
			}
			module := ""
			if mode == UIModeMounted {
				module = effectiveScriptModule(app.Doc, n)
			}
			items = append(items, MergedNavItem{
				AppID: app.ID, Category: cat, Label: label, LabelText: labelText, Path: path,
				Href:               "/apps/" + app.ID + path,
				Menu:               menuPath,
				RequiredPermission: n.RequiredPermission,
				Order:              n.Order, Icon: n.Icon, UIMode: mode,
				ScriptModule: module,
				Tags:         ResolvedNavTags(app.Doc, n),
				Down:         !app.Healthy || app.Degraded,
			})
		}
	}

	for i := range items {
		it := &items[i]
		if it.IsMenu() {
			parent := parentMenuPath(it.Menu)
			if parent != "" {
				if _, ok := menus[menuKey(it.Category, parent)]; !ok {
					warnings = append(warnings, fmt.Sprintf("sub-menu %s %q parent path %q matches no sub-menu; showing under category %q", it.AppID, it.Menu, parent, it.Category))
				}
			}
			continue
		}
		if it.Menu == "" {
			continue
		}
		if _, ok := menus[menuKey(it.Category, it.Menu)]; !ok {
			plain := it.LabelText
			if plain == "" {
				plain = it.Label
			}
			warnings = append(warnings, fmt.Sprintf("nav entry %s %q menu %q matches no sub-menu; falling back to category %q", it.AppID, plain, it.Menu, it.Category))
			it.Menu = ""
		}
	}

	for i := 0; i < len(items); i++ {
		for j := i + 1; j < len(items); j++ {
			if lessNav(items[j], items[i]) {
				items[i], items[j] = items[j], items[i]
			}
		}
	}
	return items, warnings
}

// FilterVisibleNav keeps Pages the caller may see and drops sub-menus with no visible descendants.
// pageVisible is the existing RBAC check for a Page. Sub-menu folders have no route grant of their own.
func FilterVisibleNav(items []MergedNavItem, pageVisible func(MergedNavItem) bool) []MergedNavItem {
	visiblePages := map[string]bool{}
	pageItems := make([]MergedNavItem, 0, len(items))
	menus := make([]MergedNavItem, 0)
	for _, it := range items {
		if it.IsMenu() {
			menus = append(menus, it)
			continue
		}
		if pageVisible != nil && !pageVisible(it) {
			continue
		}
		pageItems = append(pageItems, it)
		if it.Menu != "" {
			markMenuAncestors(visiblePages, it.Category, it.Menu)
		}
	}
	out := make([]MergedNavItem, 0, len(pageItems)+len(menus))
	out = append(out, pageItems...)
	for _, menu := range menus {
		if visiblePages[menuKey(menu.Category, menu.Menu)] {
			out = append(out, menu)
		}
	}
	for i := 0; i < len(out); i++ {
		for j := i + 1; j < len(out); j++ {
			if lessNav(out[j], out[i]) {
				out[i], out[j] = out[j], out[i]
			}
		}
	}
	return out
}

func markMenuAncestors(visible map[string]bool, category, path string) {
	for path != "" {
		visible[menuKey(category, path)] = true
		path = parentMenuPath(path)
	}
}
