package gateway

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"github.com/gatedock/gatedock/internal/audit"
	"github.com/gatedock/gatedock/internal/auth"
	"github.com/gatedock/gatedock/internal/store"
)

type mutationAuditKey struct{}

// mutationAuditFlag lets Core Docked App handlers suppress the duplicate
// request audit row after they emit one control-plane mutation event.
type mutationAuditFlag struct {
	emitted   bool
	requestID string
}

func quotedAuditRef(kind, name, id string) string {
	switch {
	case name == "" && id == "":
		return kind
	case name == "":
		if kind == "" {
			return id
		}
		return fmt.Sprintf("%s %s", kind, id)
	case id == "":
		if kind == "" {
			return fmt.Sprintf("%q", name)
		}
		return fmt.Sprintf("%s %q", kind, name)
	case kind == "":
		return fmt.Sprintf("%q (%s)", name, id)
	default:
		return fmt.Sprintf("%s %q (%s)", kind, name, id)
	}
}

func firstAuditName(vals ...string) string {
	for _, v := range vals {
		if v != "" {
			return v
		}
	}
	return ""
}

func roleAuditName(r *store.Role) string {
	if r == nil {
		return ""
	}
	if r.ManagedBy != "" && r.Slug != "" {
		return r.Slug
	}
	return firstAuditName(r.Label, r.Name, r.Slug, r.ID)
}

func roleAuditRef(r *store.Role) string {
	if r == nil {
		return "role"
	}
	return quotedAuditRef("role", roleAuditName(r), r.ID)
}

func userAuditRef(u *store.User) string {
	if u == nil {
		return "user"
	}
	return quotedAuditRef("user", firstAuditName(u.Username, u.DisplayName), u.ID)
}

func groupAuditRef(g *store.Group) string {
	if g == nil {
		return "group"
	}
	return quotedAuditRef("group", g.Name, g.ID)
}

func principalKind(t string) string {
	switch t {
	case store.PrincipalUser:
		return "user"
	case store.PrincipalGroup:
		return "group"
	case store.PrincipalRole:
		return "role"
	case store.PrincipalService, "service":
		return "service account"
	case store.PrincipalApp:
		return "app"
	default:
		if t == "" {
			return "principal"
		}
		return t
	}
}

func (s *Server) principalAuditRef(ctx context.Context, principalType, principalID string) string {
	kind := principalKind(principalType)
	if principalID == "" {
		return kind
	}
	p, err := s.Store.GetPrincipal(ctx, principalID)
	if err != nil || p == nil {
		return quotedAuditRef(kind, "", principalID)
	}
	kind = principalKind(p.Type)
	name := p.DisplayName
	switch p.Type {
	case store.PrincipalUser:
		name = firstAuditName(p.Slug, p.DisplayName)
	case store.PrincipalRole:
		if p.ManagedBy != "" {
			name = firstAuditName(p.Slug, p.DisplayName)
		} else {
			name = firstAuditName(p.DisplayName, p.Slug)
		}
	default:
		name = firstAuditName(p.Slug, p.DisplayName)
	}
	return quotedAuditRef(kind, name, p.ID)
}

func (s *Server) grantAuditNote(ctx context.Context, verb string, g *store.Grant) string {
	if g == nil {
		return verb
	}
	prep := "to"
	if verb == "revoked" {
		prep = "from"
	}
	return fmt.Sprintf("%s %s %s %s", verb, g.Path, prep, s.principalAuditRef(ctx, g.PrincipalType, g.PrincipalID))
}

func (s *Server) tokenOwnerAuditRef(ctx context.Context, tok *store.APIToken) string {
	if tok == nil {
		return "principal"
	}
	ownerType := tok.OwnerType
	if ownerType == "" {
		ownerType = store.PrincipalUser
	}
	ownerID := tok.OwnerID
	if ownerID == "" {
		ownerID = tok.PrincipalID
	}
	return s.principalAuditRef(ctx, ownerType, ownerID)
}

func (s *Server) auditIAM(r *http.Request, action, note string, detail any) {
	s.auditControl(r, audit.AppIAM, action, note, detail)
}

func (s *Server) auditInventory(r *http.Request, action, note string, detail any) {
	s.auditControl(r, audit.AppInventory, action, note, detail)
}

func (s *Server) auditConsole(r *http.Request, action, note string, detail any) {
	s.auditControl(r, audit.AppConsole, action, note, detail)
}

func (s *Server) auditControl(r *http.Request, appID, action, note string, detail any) {
	if s.Audit == nil {
		return
	}
	ev := audit.ControlEvent{
		AppID: appID, Method: r.Method, Action: action, Note: note,
		ClientIP: auth.ClientIP(r), EventType: "iam", Detail: detail,
	}
	if id := auth.FromContext(r.Context()); id != nil {
		ev.ActorUserID, ev.ActorUsername = id.UserID, id.Username
		ev.CallerType = id.CallerType
		ev.TokenID = id.TokenID
	}
	if flag, ok := r.Context().Value(mutationAuditKey{}).(*mutationAuditFlag); ok && flag != nil {
		ev.RequestID = flag.requestID
		flag.emitted = true
	}
	channel := s.auditChannel(r, auth.FromContext(r.Context()))
	ev.Channel = channel
	ev.Console = s.auditConsoleID(r, channel)
	s.Audit.Control(r.Context(), ev)
}

func (s *Server) auditAuthContext(r *http.Request) context.Context {
	channel := s.auditChannel(r, auth.FromContext(r.Context()))
	ctx := audit.WithChannel(r.Context(), channel)
	return audit.WithConsole(ctx, s.auditConsoleID(r, channel))
}

func (s *Server) auditAuthDenied(r *http.Request, denyReason string) {
	if s.Audit == nil {
		return
	}
	if denyReason == "" {
		denyReason = store.DenyUnauthenticated
	}
	detail := map[string]string{
		"deny_reason": denyReason,
		"path":        r.URL.Path,
		"method":      r.Method,
	}
	s.Audit.Auth(s.auditAuthContext(r), "", "", "auth.denied", r.Method, auth.ClientIP(r), detail)
}

func inventoryPatchAudit(appID string, enabled *bool, changed []string) (action, note string) {
	ref := quotedAuditRef("", appID, "")
	if enabled != nil {
		if *enabled {
			return "app.enable", "enabled Docked App " + ref
		}
		return "app.disable", "disabled Docked App " + ref
	}
	if len(changed) == 0 {
		return "app.update", "updated Docked App " + ref
	}
	return "app.update", "updated " + strings.Join(changed, ", ") + " for Docked App " + ref
}
