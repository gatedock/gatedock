package gateway

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gatedock/gatedock/internal/auth"
	"github.com/gatedock/gatedock/internal/store"
)

func TestAuditChannelDerivation(t *testing.T) {
	s := &Server{}
	cases := []struct {
		name   string
		path   string
		caller string
		want   string
	}{
		{name: "mcp", path: "/mcp", caller: store.CallerPAT, want: store.ChannelMCP},
		{name: "api", path: "/apps/demo/api/x", caller: store.CallerPAT, want: store.ChannelAPI},
		{name: "service", path: "/apps/demo/api/x", caller: store.CallerService, want: store.ChannelAPI},
		{name: "app", path: "/apps/demo/api/x", caller: store.CallerApp, want: store.ChannelApp},
		{name: "web", path: "/apps/demo/api/x", caller: store.CallerUser, want: store.ChannelWeb},
		{name: "console root", path: "/", caller: store.CallerUser, want: store.ChannelWeb},
		{name: "console api", path: "/api/console/me", caller: store.CallerUser, want: store.ChannelWeb},
		{name: "bearer without identity", path: "/apps/demo/api/x", want: store.ChannelAPI},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, tc.path, nil)
			if tc.name == "bearer without identity" {
				req.Header.Set("Authorization", "Bearer gd_test")
			}
			var id *auth.Identity
			if tc.caller != "" {
				id = &auth.Identity{CallerType: tc.caller}
			}
			if got := s.auditChannel(req, id); got != tc.want {
				t.Fatalf("channel=%q want %q", got, tc.want)
			}
		})
	}
	if got := s.auditChannel(nil, nil); got != store.ChannelSystem {
		t.Fatalf("system channel=%q", got)
	}
}

func TestAuditConsoleDerivation(t *testing.T) {
	s := &Server{}
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	if got := s.auditConsoleID(req, store.ChannelWeb); got != store.DefaultWebConsoleID {
		t.Fatalf("root console=%q", got)
	}
	api := httptest.NewRequest(http.MethodGet, "/apps/demo/api/x", nil)
	if got := s.auditConsoleID(api, store.ChannelWeb); got != store.ConsoleDirect {
		t.Fatalf("unprefixed web console=%q", got)
	}
	if got := s.auditConsoleID(api, store.ChannelAPI); got != "" {
		t.Fatalf("api console=%q", got)
	}
	if got := s.consoleForLoginReturn("/"); got != store.DefaultWebConsoleID {
		t.Fatalf("login return console=%q", got)
	}
	if got := s.consoleForLoginReturn("/apps/audit/"); got != store.ConsoleDirect {
		t.Fatalf("login return apps console=%q", got)
	}
}
