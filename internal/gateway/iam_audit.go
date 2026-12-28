package gateway

import (
	"context"
	"fmt"
	"net/http"

	"github.com/gatedock/gatedock/internal/auth"
	"github.com/gatedock/gatedock/internal/store"
)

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
	if s.Audit == nil {
		return
	}
	actorID, actorName := "", ""
	if id := auth.FromContext(r.Context()); id != nil {
		actorID, actorName = id.UserID, id.Username
	}
	s.Audit.IAM(r.Context(), actorID, actorName, action, note, detail)
}
