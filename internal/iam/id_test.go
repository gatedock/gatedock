package iam

import (
	"strings"
	"testing"
)

func TestNewPrefixedIDKeepsFullRandomness(t *testing.T) {
	raw := NewID()
	if len(raw) != 32 {
		t.Fatalf("NewID length=%d want 32 hex chars", len(raw))
	}
	id := NewPrefixedID("usr")
	if !strings.HasPrefix(id, "usr_") {
		t.Fatalf("prefixed id %q missing usr_", id)
	}
	if got := strings.TrimPrefix(id, "usr_"); len(got) != 32 {
		t.Fatalf("prefixed suffix length=%d want 32", len(got))
	}
}

func TestTypedIDHelpers(t *testing.T) {
	cases := []struct {
		name   string
		id     string
		prefix string
	}{
		{"user", NewUserID(), "usr_"},
		{"group", NewGroupID(), "grp_"},
		{"role", NewRoleID(), "rol_"},
		{"service", NewServiceAccountID(), "sa_"},
		{"grant", NewGrantID(), "grt_"},
		{"edge", NewEdgeID(), "edg_"},
		{"token", NewTokenID(), "tok_"},
		{"identity", NewIdentityID(), "uid_"},
	}
	for _, tc := range cases {
		if !strings.HasPrefix(tc.id, tc.prefix) {
			t.Fatalf("%s id %q missing prefix %s", tc.name, tc.id, tc.prefix)
		}
		if len(strings.TrimPrefix(tc.id, tc.prefix)) != 32 {
			t.Fatalf("%s id %q does not keep 128-bit suffix", tc.name, tc.id)
		}
	}
}
