package auth

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"strings"

	"github.com/gatedock/gatedock/internal/audit"
	"github.com/gatedock/gatedock/internal/iam"
	"github.com/gatedock/gatedock/internal/store"
)

// SSOClaims are normalized identity claims from an IdP (OIDC or SAML).
type SSOClaims struct {
	// SubjectKey is the stable lookup key stored in users.oidc_subject
	// (e.g. "saml:<user_id>" or "oidc:<issuer-host>:<sub>").
	SubjectKey  string
	Username    string
	Email       string
	DisplayName string
	// Groups are GateDock group names after IdP value mapping.
	Groups []string
}

// Provisioner creates or updates users on first SSO login and syncs IdP-mapped groups.
type Provisioner struct {
	Store store.Store
	Audit *audit.Logger
}

// UpsertFromSSO provisions a user from SSO claims and syncs IdP-mapped group membership.
// Direct (non-IdP-mapped) group memberships are left untouched.
func (p *Provisioner) UpsertFromSSO(ctx context.Context, claims SSOClaims) (*store.User, error) {
	if p == nil || p.Store == nil {
		return nil, fmt.Errorf("provisioner not configured")
	}
	claims.SubjectKey = strings.TrimSpace(claims.SubjectKey)
	claims.Username = strings.TrimSpace(claims.Username)
	claims.Email = strings.TrimSpace(claims.Email)
	claims.DisplayName = strings.TrimSpace(claims.DisplayName)
	if claims.SubjectKey == "" {
		return nil, fmt.Errorf("SSO subject is required")
	}
	if claims.Username == "" {
		return nil, fmt.Errorf("SSO username is required")
	}

	user, err := p.Store.GetUserByOIDCSubject(ctx, claims.SubjectKey)
	if err != nil && !errors.Is(err, store.ErrNotFound) {
		return nil, err
	}
	if errors.Is(err, store.ErrNotFound) {
		user, err = p.createSSOUser(ctx, claims)
		if err != nil {
			return nil, err
		}
	} else {
		if !user.Enabled {
			return nil, fmt.Errorf("user disabled")
		}
		user.Email = claims.Email
		if claims.DisplayName != "" {
			user.DisplayName = claims.DisplayName
		}
		if err := p.Store.UpdateUser(ctx, user); err != nil {
			return nil, err
		}
	}

	if err := p.syncGroups(ctx, user.ID, claims.Groups); err != nil {
		return nil, err
	}
	return user, nil
}

func (p *Provisioner) createSSOUser(ctx context.Context, claims SSOClaims) (*store.User, error) {
	// Never take over an existing local (or other) account by username alone.
	if existing, err := p.Store.GetUserByUsername(ctx, claims.Username); err == nil {
		if existing.OIDCSubject != "" && existing.OIDCSubject != claims.SubjectKey {
			return nil, fmt.Errorf("username %q is already linked to another SSO identity", claims.Username)
		}
		if existing.OIDCSubject == "" {
			return nil, fmt.Errorf("username %q already exists; refusing to bind SSO identity by username", claims.Username)
		}
	} else if !errors.Is(err, store.ErrNotFound) {
		return nil, err
	}

	user := &store.User{
		ID:          iam.NewUserID(),
		Username:    claims.Username,
		Email:       claims.Email,
		DisplayName: claims.DisplayName,
		IsLocal:     false,
		OIDCSubject: claims.SubjectKey,
	}
	if user.DisplayName == "" {
		user.DisplayName = claims.Username
	}
	if err := p.Store.CreateUser(ctx, user); err != nil {
		return nil, err
	}
	return user, nil
}

func (p *Provisioner) syncGroups(ctx context.Context, userID string, wantNames []string) error {
	want := uniqueNonEmpty(wantNames)
	wantSet := make(map[string]struct{}, len(want))
	for _, name := range want {
		wantSet[name] = struct{}{}
	}

	current, err := p.Store.ListUserGroups(ctx, userID)
	if err != nil {
		return err
	}
	currentMapped := map[string]store.Group{}
	for _, g := range current {
		if g.IdPMapped {
			currentMapped[g.Name] = g
		}
	}

	for name := range wantSet {
		normalized, err := iam.NormalizePrincipalName(name)
		if err != nil {
			p.skipInvalidGroup(ctx, userID, name, err)
			continue
		}
		name = normalized
		if mappedGroupPresent(currentMapped, name) {
			continue
		}
		group, err := p.ensureMappedGroup(ctx, name)
		if err != nil {
			return err
		}
		if err := p.Store.AddUserToGroup(ctx, userID, group.ID); err != nil {
			return err
		}
	}

	for name, g := range currentMapped {
		if mappedWanted(wantSet, name) {
			continue
		}
		if err := p.Store.RemoveUserFromGroup(ctx, userID, g.ID); err != nil {
			return err
		}
	}
	return nil
}

func mappedGroupPresent(current map[string]store.Group, name string) bool {
	if _, ok := current[name]; ok {
		return true
	}
	for existing := range current {
		if iam.NamesEqualFold(existing, name) {
			return true
		}
	}
	return false
}

func mappedWanted(want map[string]struct{}, name string) bool {
	if _, ok := want[name]; ok {
		return true
	}
	for candidate := range want {
		normalized, err := iam.NormalizePrincipalName(candidate)
		if err != nil {
			continue
		}
		if iam.NamesEqualFold(normalized, name) {
			return true
		}
	}
	return false
}

func (p *Provisioner) skipInvalidGroup(ctx context.Context, userID, name string, cause error) {
	encoded, _ := json.Marshal(name)
	log.Printf("idp group sync skipped invalid name %s: %v", encoded, cause)
	if p.Audit == nil {
		return
	}
	username := ""
	if user, err := p.Store.GetUser(ctx, userID); err == nil && user != nil {
		username = user.Username
	}
	p.Audit.Control(ctx, audit.ControlEvent{
		ActorUserID:   userID,
		ActorUsername: username,
		AppID:         audit.AppAuth,
		Method:        "",
		Action:        "group.sync.skip",
		Note:          "skipped invalid IdP group name " + string(encoded),
		EventType:     "iam",
		Detail: map[string]string{
			"group":  name,
			"reason": cause.Error(),
			"user":   username,
		},
	})
}

func (p *Provisioner) ensureMappedGroup(ctx context.Context, name string) (*store.Group, error) {
	normalized, err := iam.NormalizePrincipalName(name)
	if err != nil {
		return nil, err
	}
	name = normalized
	g, err := p.Store.GetGroupByName(ctx, name)
	if err == nil {
		if !g.IdPMapped {
			g.IdPMapped = true
			if err := p.Store.UpdateGroup(ctx, g); err != nil {
				return nil, err
			}
		}
		return g, nil
	}
	if !errors.Is(err, store.ErrNotFound) {
		return nil, err
	}
	g = &store.Group{
		ID:          iam.NewGroupID(),
		Name:        name,
		Description: "Synced from IdP",
		IdPMapped:   true,
	}
	if err := p.Store.CreateGroup(ctx, g); err != nil {
		return nil, err
	}
	return g, nil
}

// MapIdPGroups applies GroupMapping to raw IdP group/affiliation values.
func MapIdPGroups(raw []string, mapping map[string]string) []string {
	out := make([]string, 0, len(raw))
	for _, v := range raw {
		v = strings.TrimSpace(v)
		if v == "" {
			continue
		}
		if mapping != nil {
			if mapped, ok := mapping[v]; ok {
				v = strings.TrimSpace(mapped)
				if v == "" {
					continue
				}
			}
		}
		out = append(out, v)
	}
	return uniqueNonEmpty(out)
}

func uniqueNonEmpty(in []string) []string {
	seen := make(map[string]struct{}, len(in))
	out := make([]string, 0, len(in))
	for _, v := range in {
		v = strings.TrimSpace(v)
		if v == "" {
			continue
		}
		if _, ok := seen[v]; ok {
			continue
		}
		seen[v] = struct{}{}
		out = append(out, v)
	}
	return out
}
