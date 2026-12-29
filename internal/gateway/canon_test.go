package gateway

import "testing"

func TestCanonicalizeAppsPath(t *testing.T) {
	ok := []struct {
		in, app, rest, grant string
	}{
		{"/apps/demo/", "demo", "/", "/Routes/demo"},
		{"/apps/demo", "demo", "/", "/Routes/demo"},
		{"/apps/demo/hello", "demo", "/hello", "/Routes/demo/hello"},
		{"/apps/demo/api/add", "demo", "/api/add", "/Routes/demo/api/add"},
		{"/apps/demo/foo/../bar", "demo", "/bar", "/Routes/demo/bar"},
		{"/apps/demo/./api/add", "demo", "/api/add", "/Routes/demo/api/add"},
		{"/apps/demo//api///add", "demo", "/api/add", "/Routes/demo/api/add"},
		{"/apps/demo/api/add/", "demo", "/api/add", "/Routes/demo/api/add"},
		{"/apps/Calc/API", "Calc", "/API", "/Routes/Calc/API"},
		{"/apps/demo/foo%20bar", "demo", "/foo bar", "/Routes/demo/foo bar"},
	}
	for _, tc := range ok {
		got, err := CanonicalizeAppsPath(tc.in)
		if err != nil {
			t.Errorf("%q: unexpected error %v", tc.in, err)
			continue
		}
		if got.AppID != tc.app || got.Rest != tc.rest || got.GrantPath != tc.grant {
			t.Errorf("%q: got app=%q rest=%q grant=%q", tc.in, got.AppID, got.Rest, got.GrantPath)
		}
	}

	bad := []string{
		"/apps/demo/../iam/api/users",
		"/apps/demo/foo/../../iam",
		"/apps/demo/%2e%2e/iam",
		"/apps/demo/%2E%2E/secret",
		"/apps/demo/foo%2Fbar",
		"/apps/demo/foo%2fbar",
		"/apps/demo/foo%5Cbar",
		"/apps/demo/foo%5cbar",
		"/apps/demo/%252e%252e/iam",
		"/apps/demo/foo%252Fbar",
		"/apps/demo/%00",
		"/apps/demo/%zz",
		"/apps/demo/%2",
		"/apps/demo/foo\\bar",
		"/apps/",
		"/apps",
		"/other/demo/x",
	}
	for _, in := range bad {
		if _, err := CanonicalizeAppsPath(in); err == nil {
			t.Errorf("%q: expected rejection", in)
		}
	}
}

func TestCanonicalizeAppsPathCaseSensitive(t *testing.T) {
	a, err := CanonicalizeAppsPath("/apps/demo/API/add")
	if err != nil {
		t.Fatal(err)
	}
	b, err := CanonicalizeAppsPath("/apps/demo/api/add")
	if err != nil {
		t.Fatal(err)
	}
	if a.GrantPath == b.GrantPath {
		t.Fatalf("case should be preserved: %q vs %q", a.GrantPath, b.GrantPath)
	}
}
