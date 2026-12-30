package gateway

import (
	"net/http"
	"net/url"
	"testing"
)

func TestJoinUpstreamPath(t *testing.T) {
	cases := []struct {
		name    string
		base    string
		rest    string
		want    string
		wantRaw string
	}{
		{name: "root empty", base: "https://app.example", rest: "/foo/bar.jpg", want: "/foo/bar.jpg"},
		{name: "root slash", base: "https://app.example/", rest: "/foo/bar.jpg", want: "/foo/bar.jpg"},
		{name: "base path", base: "https://legacy.example.com/selfserv", rest: "/foo/bar.jpg", want: "/selfserv/foo/bar.jpg"},
		{name: "base trailing slash", base: "https://legacy.example.com/selfserv/", rest: "/foo/bar.jpg", want: "/selfserv/foo/bar.jpg"},
		{name: "root rest", base: "https://legacy.example.com/selfserv", rest: "/", want: "/selfserv/"},
		{name: "encoded rest", base: "https://legacy.example.com/selfserv", rest: "/foo/a b.jpg", want: "/selfserv/foo/a b.jpg", wantRaw: "/selfserv/foo/a%20b.jpg"},
		{name: "encoded base", base: "https://legacy.example.com/self%20serv", rest: "/foo", want: "/self serv/foo", wantRaw: "/self%20serv/foo"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			target, err := url.Parse(tc.base)
			if err != nil {
				t.Fatal(err)
			}
			got, raw := joinUpstreamPath(target, tc.rest)
			if got != tc.want {
				t.Fatalf("path=%q want %q", got, tc.want)
			}
			if raw != tc.wantRaw {
				t.Fatalf("raw=%q want %q", raw, tc.wantRaw)
			}
		})
	}
}

func TestRewriteProxyLocation(t *testing.T) {
	target, err := url.Parse("https://legacy.example.com/selfserv")
	if err != nil {
		t.Fatal(err)
	}
	root, err := url.Parse("https://legacy.example.com")
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name         string
		loc          string
		target       *url.URL
		prefix       string
		mode         string
		upstreamPath string
		want         string
		untouched    bool
	}{
		{
			name:   "apps absolute same-host strips base",
			loc:    "https://legacy.example.com/selfserv/foo/bar",
			target: target, prefix: "/apps/my_app", mode: proxyMapApps,
			upstreamPath: "/selfserv/foo", want: "/apps/my_app/foo/bar",
		},
		{
			name:   "apps relative root",
			loc:    "/selfserv/login",
			target: target, prefix: "/apps/my_app", mode: proxyMapApps,
			upstreamPath: "/selfserv/foo", want: "/apps/my_app/login",
		},
		{
			name:   "apps relative no slash resolves against upstream path",
			loc:    "next",
			target: target, prefix: "/apps/my_app", mode: proxyMapApps,
			upstreamPath: "/selfserv/foo/bar", want: "/apps/my_app/foo/next",
		},
		{
			name:   "apps other host untouched",
			loc:    "https://other.example/selfserv/foo",
			target: target, prefix: "/apps/my_app", mode: proxyMapApps,
			upstreamPath: "/selfserv/foo", want: "https://other.example/selfserv/foo", untouched: true,
		},
		{
			name:   "apps location outside base maps remainder as-is",
			loc:    "/outside",
			target: target, prefix: "/apps/my_app", mode: proxyMapApps,
			upstreamPath: "/selfserv/foo", want: "/apps/my_app/outside",
		},
		{
			name:   "apps root base keeps current mapping",
			loc:    "/login",
			target: root, prefix: "/apps/my_app", mode: proxyMapApps,
			upstreamPath: "/foo", want: "/apps/my_app/login",
		},
		{
			name:   "apps preserves query",
			loc:    "/selfserv/foo?x=1",
			target: target, prefix: "/apps/my_app", mode: proxyMapApps,
			upstreamPath: "/selfserv/foo", want: "/apps/my_app/foo?x=1",
		},
		{
			name:   "default app absolute same-host strips base",
			loc:    "https://legacy.example.com/selfserv/desk/login",
			target: target, prefix: "/desk", mode: proxyMapDefaultApp,
			upstreamPath: "/selfserv/desk/other.php", want: "/desk/login",
		},
		{
			name:   "default app relative root",
			loc:    "/selfserv/desk/login",
			target: target, prefix: "/desk", mode: proxyMapDefaultApp,
			upstreamPath: "/selfserv/desk/other.php", want: "/desk/login",
		},
		{
			name:   "default app relative no slash",
			loc:    "login",
			target: target, prefix: "/desk", mode: proxyMapDefaultApp,
			upstreamPath: "/selfserv/desk/other.php", want: "/desk/login",
		},
		{
			name:   "default app other host untouched",
			loc:    "https://other.example/desk/login",
			target: target, prefix: "/desk", mode: proxyMapDefaultApp,
			upstreamPath: "/selfserv/desk/other.php", want: "https://other.example/desk/login", untouched: true,
		},
		{
			name:   "default app location outside base keeps path",
			loc:    "/outside",
			target: target, prefix: "/desk", mode: proxyMapDefaultApp,
			upstreamPath: "/selfserv/desk/other.php", want: "/outside",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := rewriteProxyLocation(tc.loc, tc.target, upstreamBasePath(tc.target), tc.prefix, tc.mode, tc.upstreamPath)
			if tc.untouched {
				if ok {
					t.Fatalf("rewrote other-host Location to %q", got)
				}
				return
			}
			if !ok {
				t.Fatal("expected rewrite")
			}
			if got != tc.want {
				t.Fatalf("got %q want %q", got, tc.want)
			}
		})
	}
}

func TestRewriteProxySetCookie(t *testing.T) {
	target, err := url.Parse("https://legacy.example.com/selfserv")
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name   string
		raw    string
		prefix string
		mode   string
		want   string
	}{
		{
			name:   "apps strips base path",
			raw:    "sid=1; Path=/selfserv/foo; HttpOnly",
			prefix: "/apps/my_app", mode: proxyMapApps,
			want: "sid=1; Path=/apps/my_app/foo; HttpOnly",
		},
		{
			name:   "apps root path scopes to app prefix",
			raw:    "sid=1; Path=/",
			prefix: "/apps/my_app", mode: proxyMapApps,
			want: "sid=1; Path=/apps/my_app/",
		},
		{
			name:   "apps drops upstream Domain",
			raw:    "sid=1; Path=/selfserv; Domain=legacy.example.com",
			prefix: "/apps/my_app", mode: proxyMapApps,
			want: "sid=1; Path=/apps/my_app/",
		},
		{
			name:   "apps leaves other Domain",
			raw:    "sid=1; Path=/selfserv; Domain=example.com",
			prefix: "/apps/my_app", mode: proxyMapApps,
			want: "sid=1; Path=/apps/my_app/; Domain=example.com",
		},
		{
			name:   "default app strips base path",
			raw:    "sid=1; Path=/selfserv/desk",
			prefix: "/desk", mode: proxyMapDefaultApp,
			want: "sid=1; Path=/desk",
		},
		{
			name:   "default app root path scopes to Web Console prefix",
			raw:    "sid=1; Path=/",
			prefix: "/desk", mode: proxyMapDefaultApp,
			want: "sid=1; Path=/desk/",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := rewriteProxySetCookie(tc.raw, target, upstreamBasePath(target), tc.prefix, tc.mode)
			if got != tc.want {
				t.Fatalf("got %q want %q", got, tc.want)
			}
		})
	}
}

func TestRewriteProxyResponseLeavesOtherHost(t *testing.T) {
	target, _ := url.Parse("https://legacy.example.com/selfserv")
	resp := &http.Response{Header: make(http.Header), Request: &http.Request{URL: &url.URL{Path: "/selfserv/foo"}}}
	resp.Header.Set("Location", "https://cdn.example/x")
	rewriteProxyResponse(resp, target, "/apps/my_app", proxyMapApps)
	if got := resp.Header.Get("Location"); got != "https://cdn.example/x" {
		t.Fatalf("Location=%q", got)
	}
}
