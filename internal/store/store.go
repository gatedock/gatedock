// Package store defines the plain-SQL persistence interface for GateDock.
package store

import (
	"context"
	"encoding/json"
	"strings"
	"time"
)

// Store is the swappable persistence layer (SQLite default; Postgres-ready).
type Store interface {
	Close() error
	Migrate(ctx context.Context) error

	// Users
	CreateUser(ctx context.Context, u *User) error
	GetUser(ctx context.Context, id string) (*User, error)
	GetUserByUsername(ctx context.Context, username string) (*User, error)
	GetUserByOIDCSubject(ctx context.Context, subject string) (*User, error)
	ListUsers(ctx context.Context) ([]User, error)
	UpdateUser(ctx context.Context, u *User) error
	SetUserPassword(ctx context.Context, userID, passwordHash string) error

	// Groups
	CreateGroup(ctx context.Context, g *Group) error
	GetGroup(ctx context.Context, id string) (*Group, error)
	GetGroupByName(ctx context.Context, name string) (*Group, error)
	ListGroups(ctx context.Context) ([]Group, error)
	UpdateGroup(ctx context.Context, g *Group) error
	DeleteGroup(ctx context.Context, id string) error
	AddUserToGroup(ctx context.Context, userID, groupID string) error
	RemoveUserFromGroup(ctx context.Context, userID, groupID string) error
	ListUserGroups(ctx context.Context, userID string) ([]Group, error)
	ListGroupMembers(ctx context.Context, groupID string) ([]User, error)

	// Roles
	CreateRole(ctx context.Context, r *Role) error
	GetRole(ctx context.Context, id string) (*Role, error)
	ListRoles(ctx context.Context) ([]Role, error)
	UpdateRole(ctx context.Context, r *Role) error
	DeleteRole(ctx context.Context, id string) error
	AssignRole(ctx context.Context, principalType, principalID, roleID string) error
	UnassignRole(ctx context.Context, principalType, principalID, roleID string) error
	ListPrincipalRoles(ctx context.Context, principalType, principalID string) ([]Role, error)
	ListRoleAssignees(ctx context.Context, roleID string) ([]RoleAssignment, error)
	AddRoleNesting(ctx context.Context, parentRoleID, childRoleID string) error
	RemoveRoleNesting(ctx context.Context, parentRoleID, childRoleID string) error
	// SyncAppRoles live-syncs app-provided roles for one Docked App instance.
	// Returns true when principals or grants changed.
	SyncAppRoles(ctx context.Context, appID string, roles []AppProvidedRole) (bool, error)

	// Unified principals / inheritance graph
	GetPrincipal(ctx context.Context, id string) (*Principal, error)
	ListPrincipals(ctx context.Context) ([]Principal, error)
	CreatePrincipalEdge(ctx context.Context, e *PrincipalEdge) error
	DeletePrincipalEdge(ctx context.Context, subjectID, inheritsFromID, source string) error
	ListPrincipalEdges(ctx context.Context) ([]PrincipalEdge, error)
	ListAllGrants(ctx context.Context) ([]Grant, error)

	// Grants
	CreateGrant(ctx context.Context, g *Grant) error
	GetGrant(ctx context.Context, id string) (*Grant, error)
	DeleteGrant(ctx context.Context, id string) error
	ListGrants(ctx context.Context, filter GrantFilter) ([]Grant, error)
	ListPrincipalGrants(ctx context.Context, principalType, principalID string) ([]Grant, error)

	// Sessions
	CreateSession(ctx context.Context, s *Session) error
	GetSession(ctx context.Context, id string) (*Session, error)
	TouchSession(ctx context.Context, id string, lastSeen time.Time) error
	DeleteSession(ctx context.Context, id string) error
	DeleteUserSessions(ctx context.Context, userID string) error

	// Tokens
	CreateToken(ctx context.Context, t *APIToken) error
	GetTokenByHash(ctx context.Context, hash string) (*APIToken, error)
	GetToken(ctx context.Context, id string) (*APIToken, error)
	ListTokens(ctx context.Context, filter TokenFilter) ([]APIToken, error)
	RevokeToken(ctx context.Context, id string) error
	TouchToken(ctx context.Context, id string, lastUsed time.Time) error

	// Docked Apps inventory
	CreateDockedApp(ctx context.Context, a *DockedApp) error
	GetDockedApp(ctx context.Context, id string) (*DockedApp, error)
	ListDockedApps(ctx context.Context) ([]DockedApp, error)
	UpdateDockedApp(ctx context.Context, a *DockedApp) error
	DeleteDockedApp(ctx context.Context, id string) error

	// Admin-configured Web Consoles
	CreateWebConsole(ctx context.Context, c *WebConsole) error
	GetWebConsole(ctx context.Context, id string) (*WebConsole, error)
	GetWebConsoleByPrefix(ctx context.Context, prefix string) (*WebConsole, error)
	ListWebConsoles(ctx context.Context) ([]WebConsole, error)
	UpdateWebConsole(ctx context.Context, c *WebConsole) error
	DeleteWebConsole(ctx context.Context, id string) error
	EnsureDefaultWebConsole(ctx context.Context) error

	// Pins
	ListPins(ctx context.Context, userID string) ([]Pin, error)
	SetPins(ctx context.Context, userID string, pins []Pin) error

	// User preferences (namespaced key/value JSON per user)
	ListUserPreferences(ctx context.Context, userID, namespace string) ([]UserPreference, error)
	UpsertUserPreferences(ctx context.Context, userID, namespace string, values map[string]json.RawMessage) error

	// Per-user prefs (one JSON value per key; used by DataGrid layouts)
	GetUserPref(ctx context.Context, userID, key string) (*UserPref, error)
	PutUserPref(ctx context.Context, userID, key string, value json.RawMessage) error

	// Audit
	InsertAudit(ctx context.Context, e *AuditEvent) error
	ListAudit(ctx context.Context, filter AuditFilter) ([]AuditEvent, error)
	CountAudit(ctx context.Context, filter AuditFilter) (int, error)
	// CountAuditCapped returns min(count, cap) and whether the real count exceeded cap.
	CountAuditCapped(ctx context.Context, filter AuditFilter, cap int) (int, bool, error)
	// DistinctAuditValues returns sorted distinct non-empty values for an allowlisted facet field.
	DistinctAuditValues(ctx context.Context, field string, filter AuditFilter) ([]string, error)
	DeleteAuditBefore(ctx context.Context, before time.Time) (int64, error)

	// Service accounts
	CreateServiceAccount(ctx context.Context, sa *ServiceAccount) error
	GetServiceAccount(ctx context.Context, id string) (*ServiceAccount, error)
	ListServiceAccounts(ctx context.Context) ([]ServiceAccount, error)
	UpdateServiceAccount(ctx context.Context, sa *ServiceAccount) error

	// Policy snapshot invalidation (monotonic; starts at 1).
	GetPolicyVersion(ctx context.Context) (int64, error)

	// Short-lived OIDC/SAML login state (multi-pod safe).
	PutLoginState(ctx context.Context, id, kind, payload string, expires time.Time) error
	GetLoginState(ctx context.Context, id string) (*LoginState, error)
	TakeLoginState(ctx context.Context, id string) (*LoginState, error)
	DeleteLoginState(ctx context.Context, id string) error
	ListLoginStates(ctx context.Context, kind string) ([]LoginState, error)
	DeleteExpiredLoginStates(ctx context.Context, before time.Time) (int64, error)

	// Gateway metadata (assertion signing key, etc.).
	GetMeta(ctx context.Context, key string) (string, error)
	PutMeta(ctx context.Context, key, value string) error
	EnsureMeta(ctx context.Context, key, value string) (string, error)
	// CompareAndSwapMeta replaces key with newValue only when the stored value equals oldValue.
	CompareAndSwapMeta(ctx context.Context, key, oldValue, newValue string) (bool, error)
}

// Principal types.
const (
	PrincipalUser    = "user"
	PrincipalGroup   = "group"
	PrincipalRole    = "role"
	PrincipalService = "service_account"
	PrincipalApp     = "app"
)

// Principal statuses.
const (
	PrincipalActive   = "active"
	PrincipalDisabled = "disabled"
)

// Edge sources.
const (
	EdgeSourceManual = "manual"
	EdgeSourceIdP    = "idp"
	EdgeSourceApp    = "app"
	EdgeSourceSCIM   = "scim"
)

// Caller types.
const (
	CallerUser      = "user"
	CallerPAT       = "pat"
	CallerService   = "service"
	CallerAnonymous = "anonymous"
	CallerApp       = "app"
)

// Audit channels describe how a request reached the Gateway.
const (
	ChannelWeb    = "web"
	ChannelAPI    = "api"
	ChannelApp    = "app"
	ChannelMCP    = "mcp"
	ChannelSystem = "system"
)

// ConsoleDirect is the audit console value for web requests with no matched Web Console.
const ConsoleDirect = "direct"

// User is a GateDock account.
type User struct {
	ID           string    `json:"id"`
	Username     string    `json:"username"`
	Email        string    `json:"email"`
	DisplayName  string    `json:"display_name"`
	PasswordHash string    `json:"-"`
	Disabled     bool      `json:"disabled"`
	IsLocal      bool      `json:"is_local"`
	OIDCSubject  string    `json:"oidc_subject,omitempty"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// Group is a collection of users.
type Group struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	IdPMapped   bool      `json:"idp_mapped"`
	CreatedAt   time.Time `json:"created_at"`
}

// Principal is a unified IAM actor or grouping.
type Principal struct {
	ID          string     `json:"id"`
	Type        string     `json:"type"`
	Slug        string     `json:"slug"`
	DisplayName string     `json:"display_name"`
	Email       string     `json:"email,omitempty"`
	Status      string     `json:"status"`
	ManagedBy   string     `json:"managed_by,omitempty"`
	Description string     `json:"description,omitempty"`
	LastLoginAt *time.Time `json:"last_login_at,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

// UserIdentity maps a login method onto a user principal.
type UserIdentity struct {
	ID           string     `json:"id"`
	PrincipalID  string     `json:"principal_id"`
	Provider     string     `json:"provider"`
	Subject      string     `json:"subject"`
	PasswordHash string     `json:"-"`
	Email        string     `json:"email,omitempty"`
	CreatedAt    time.Time  `json:"created_at"`
	LastUsedAt   *time.Time `json:"last_used_at,omitempty"`
}

// PrincipalEdge is one inheritance hop: subject inherits from another principal.
type PrincipalEdge struct {
	ID             string     `json:"id"`
	SubjectID      string     `json:"subject_id"`
	InheritsFromID string     `json:"inherits_from_id"`
	Source         string     `json:"source"`
	ExpiresAt      *time.Time `json:"expires_at,omitempty"`
	CreatedBy      string     `json:"created_by,omitempty"`
	Note           string     `json:"note,omitempty"`
	CreatedAt      time.Time  `json:"created_at"`
}

// Role is a named bundle of permissions.
type Role struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Label       string    `json:"label"`
	Description string    `json:"description"`
	AppID       string    `json:"app_id"` // nonempty for app-provided roles (same as managed_by)
	ManagedBy   string    `json:"managed_by,omitempty"`
	Slug        string    `json:"slug,omitempty"`
	IsPreset    bool      `json:"is_preset"`
	BuiltIn     bool      `json:"built_in"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// AppProvidedRole is one bundled role advertised by a Docked App after {app-id} expansion.
type AppProvidedRole struct {
	Slug        string
	Name        string
	Description string
	Permissions []string
}

// RoleAssignment links a principal to a role.
type RoleAssignment struct {
	PrincipalType string
	PrincipalID   string
	RoleID        string
}

// Grant is an allow-only single-string path permission.
type Grant struct {
	ID            string     `json:"id"`
	PrincipalType string     `json:"principal_type,omitempty"`
	PrincipalID   string     `json:"principal_id"`
	Path          string     `json:"path"`
	ExpiresAt     *time.Time `json:"expires_at,omitempty"`
	CreatedBy     string     `json:"created_by,omitempty"`
	Note          string     `json:"note,omitempty"`
	CreatedAt     time.Time  `json:"created_at"`
	// Derived from Path for older Console callers.
	AppID    string `json:"app_id,omitempty"`
	Category string `json:"category,omitempty"`
	// Status is computed for IAM Admin: inactive when every provider app is
	// disabled, orphaned when no installed app provides the path.
	Status     string `json:"status,omitempty"`
	StatusNote string `json:"status_note,omitempty"`
}

// GrantFilter narrows grant queries.
type GrantFilter struct {
	AppID         string
	Category      string
	Path          string
	PrincipalType string
	PrincipalID   string
}

// Session is an opaque DB-backed browser session.
type Session struct {
	ID        string
	UserID    string
	CreatedAt time.Time
	ExpiresAt time.Time
	LastSeen  time.Time
	IP        string
	UserAgent string
}

// APIToken is a hashed PAT or service token.
type APIToken struct {
	ID          string
	Name        string
	TokenHash   string
	Prefix      string
	PrincipalID string
	OwnerType   string // user | service_account (legacy: service)
	OwnerID     string
	ScopesJSON  string // JSON array of wildcard path strings; empty/NULL = unscoped
	ExpiresAt   *time.Time
	RevokedAt   *time.Time
	LastUsedAt  *time.Time
	CreatedAt   time.Time
	CreatedBy   string
}

// TokenFilter narrows token queries.
type TokenFilter struct {
	OwnerType      string
	OwnerID        string
	IncludeRevoked bool
}

// TokenScope is one scoped permission on a token.
// Path is the resolved single-string grant path. AppID/Category are accepted
// on write for older callers and composed into Path.
type TokenScope struct {
	Path     string `json:"path"`
	AppID    string `json:"app_id,omitempty"`
	Category string `json:"category,omitempty"`
}

// DockedApp is an inventory registration.
type DockedApp struct {
	ID               string     `json:"id"`
	BaseURL          string     `json:"base_url"`
	MetadataURL      string     `json:"metadata_url"`
	MetadataETag     string     `json:"metadata_etag,omitempty"`
	NavLabelOverride string     `json:"nav_label_override"`
	CategoryOverride string     `json:"category_override"`
	Core             bool       `json:"core"`
	Enabled          bool       `json:"enabled"`
	DiscoveryJSON    string     `json:"discovery_json"`
	PermissionsJSON  string     `json:"permissions_json"`
	OpenAPIJSON      string     `json:"openapi_json,omitempty"`
	AppVersion       string     `json:"version,omitempty"`
	DefaultUIMode    string     `json:"default_ui_mode,omitempty"`
	ProvidesJSON     string     `json:"provides_json,omitempty"`
	RequiresJSON     string     `json:"requires_json,omitempty"`
	PackagesJSON     string     `json:"packages_json,omitempty"`
	LastDiscoveryAt  *time.Time `json:"last_discovery_at,omitempty"`
	Healthy          bool       `json:"healthy"`
	HealthFailures   int        `json:"-"`
	HealthMessage    string     `json:"health_message"`
	CreatedAt        time.Time  `json:"created_at"`
	UpdatedAt        time.Time  `json:"updated_at"`
}

// DefaultWebConsoleID is the built-in embedded Web Console.
const DefaultWebConsoleID = "default"

// WebConsole is an admin-configured Web Console mounted at a URL prefix.
type WebConsole struct {
	ID             string    `json:"id"`
	DisplayName    string    `json:"display_name"`
	Prefix         string    `json:"prefix"`
	ScriptModule   string    `json:"script_module"`
	Stylesheet     string    `json:"stylesheet"`
	Enabled        bool      `json:"enabled"`
	NavTagsInclude []string  `json:"nav_tags_include"`
	NavTagsExclude []string  `json:"nav_tags_exclude"`
	AllowAnonymous bool      `json:"allow_anonymous"`
	DefaultApp     string    `json:"default_app"`
	DirectPaths    []string  `json:"direct_paths"`
	Builtin        bool      `json:"builtin"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

// Pin is a user-pinned nav shortcut.
type Pin struct {
	AppID    string `json:"app_id"`
	Path     string `json:"path"`
	Label    string `json:"label"`
	Category string `json:"category"`
	Order    int    `json:"order"`
}

// UserPreference is one namespaced key/value preference for a user.
type UserPreference struct {
	Namespace string          `json:"namespace"`
	Key       string          `json:"key"`
	Value     json.RawMessage `json:"value"`
	UpdatedAt time.Time       `json:"updated_at"`
}

// UserPref is one per-user JSON preference value.
type UserPref struct {
	Key       string          `json:"key"`
	Value     json.RawMessage `json:"value"`
	UpdatedAt time.Time       `json:"updated_at"`
}

// Branding is the Console chrome document. It comes from startup config, not the database.
type Branding struct {
	OrgTitle    string `json:"org_title"`
	Subtitle    string `json:"subtitle,omitempty"`
	LogoURL     string `json:"logo_url"`
	HeaderColor string `json:"header_color"`
	HeaderBG    string `json:"header_bg,omitempty"`
	NavBG       string `json:"nav_bg,omitempty"`
	FontFamily  string `json:"font_family,omitempty"`
	AccentColor string `json:"accent_color"`
	CustomCSS   string `json:"custom_css"`
}

// Gateway audit reason codes. Deny and error notes start with one of these.
const (
	OutcomeAllow = "allow"
	OutcomeDeny  = "deny"
	OutcomeError = "error"

	DenyUnauthenticated   = "unauthenticated"
	DenyMissingPermission = "missing_permission"
	DenyTokenRevoked      = "token_revoked"
	DenySessionExpired    = "session_expired"
	DenyUnknownApp        = "unknown_app"
	DenyBadPath           = "bad_path"
	DenyUnknownTool       = "unknown_tool"
	DenyAppUnavailable    = "app_unavailable"
	DenyBadRequest        = "bad_request"

	ErrorUpstreamUnreachable = "upstream_unreachable"
	ErrorUpstreamTimeout     = "upstream_timeout"
	ErrorUpstreamBadResponse = "upstream_bad_response"
)

// ReasonNote builds a Gateway audit note that starts with a stable reason code.
func ReasonNote(code, detail string) string {
	if detail == "" {
		return code
	}
	return code + ": " + detail
}

// AuditReason returns the leading Gateway reason code from a note, if any.
func AuditReason(note string) string {
	code := note
	if i := strings.IndexAny(note, ": "); i >= 0 {
		code = note[:i]
	}
	switch code {
	case DenyUnauthenticated, DenyMissingPermission, DenyTokenRevoked, DenySessionExpired,
		DenyUnknownApp, DenyBadPath, DenyUnknownTool, DenyAppUnavailable, DenyBadRequest,
		ErrorUpstreamUnreachable, ErrorUpstreamTimeout, ErrorUpstreamBadResponse:
		return code
	default:
		return ""
	}
}

// AuditEvent is one SIEM-ready audit record.
type AuditEvent struct {
	ID              int64     `json:"id"`
	Timestamp       time.Time `json:"timestamp"`
	RequestID       string    `json:"request_id"`
	ParentRequestID string    `json:"parent_request_id,omitempty"`
	ActorUserID     string    `json:"actor_user_id"`
	ActorUsername   string    `json:"actor_username"`
	CallerType      string    `json:"caller_type"`
	TokenID         string    `json:"token_id,omitempty"`
	OnBehalfOf      string    `json:"on_behalf_of,omitempty"`
	AppID           string    `json:"app_id"`
	Method          string    `json:"method"`
	Path            string    `json:"path"`
	Status          int       `json:"status"`
	Outcome         string    `json:"outcome"`
	SourceIP        string    `json:"source_ip"`
	LatencyMS       int64     `json:"latency_ms"`
	AuditNote       string    `json:"audit_note,omitempty"`
	EventType       string    `json:"event_type"` // request | iam | auth
	DetailJSON      string    `json:"detail_json,omitempty"`
	Channel         string    `json:"channel"`
	Console         string    `json:"console"`
}

// AuditFilter narrows audit queries.
type AuditFilter struct {
	UserID      string
	AppID       string
	Outcome     string
	Path        string
	AuditNote   string
	Since       time.Time // inclusive lower bound; zero means unbounded
	Until       time.Time // inclusive upper bound; zero means unbounded
	Limit       int
	Offset      int
	Cursor      string // opaque keyset cursor from the previous page
	Sort        string // allowlisted column; empty means id
	Desc        bool   // default true when Sort is empty
	EventType   string
	Method      string
	Status      string
	StatusClass string // 2xx, 3xx, 4xx, or 5xx
	Username    string
	SourceIP    string
	CallerType  string // exact, or comma-separated values
	Channel     string
	Console     string
	// Unlimited skips the default LIMIT so CSV export can stream every match.
	Unlimited bool
}

// AuditFacetColumn maps a facets `field` query value to an audit_events column.
func AuditFacetColumn(field string) (string, bool) {
	switch field {
	case "method", "app_id", "outcome", "event_type", "channel", "console", "caller_type":
		return field, true
	default:
		return "", false
	}
}

// ServiceAccount is a non-human principal for automation / app-to-app.
type ServiceAccount struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Disabled    bool      `json:"disabled"`
	CreatedAt   time.Time `json:"created_at"`
}

// LoginState is short-lived SSO handshake state shared across Gateway pods.
type LoginState struct {
	ID        string
	Kind      string
	Payload   string
	ExpiresAt time.Time
}
