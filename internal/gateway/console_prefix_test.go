package gateway

import "testing"

func TestValidateConsolePrefix(t *testing.T) {
	ok := []string{"/", "/ops", "/selfserv", "/ops/night"}
	for _, p := range ok {
		if err := ValidateConsolePrefix(p); err != nil {
			t.Fatalf("%s: %v", p, err)
		}
	}
	bad := []string{
		"", "/api", "/api/x", "/apps", "/apps/iam", "/auth", "/_gatedock",
		"/.well-known", "/healthz", "/login", "/mcp", "/console", "/vendor", "/assets",
		"/favicon.svg", "/gatedock-mark-light.svg", "/gatedock-mark-dark.svg",
		"/../x", "/ops?x=1", "//evil",
	}
	for _, p := range bad {
		if err := ValidateConsolePrefix(p); err == nil {
			t.Fatalf("%s: expected error", p)
		}
	}
}

func TestConsolePrefixesOverlap(t *testing.T) {
	if ConsolePrefixesOverlap("/", "/ops") {
		t.Fatal("/ and /ops should not overlap")
	}
	if !ConsolePrefixesOverlap("/ops", "/ops") {
		t.Fatal("same prefix overlaps")
	}
	if !ConsolePrefixesOverlap("/ops", "/ops/night") {
		t.Fatal("/ops and /ops/night overlap")
	}
	if ConsolePrefixesOverlap("/op", "/ops") {
		t.Fatal("/op and /ops should not overlap")
	}
}

func TestValidateConsoleAssetPath(t *testing.T) {
	if err := ValidateConsoleAssetPath("/apps/fixture-mounted/ui/ops-console.js", false); err != nil {
		t.Fatal(err)
	}
	if err := ValidateConsoleAssetPath("", true); err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{"", "https://evil.example/x.js", "//evil.example/x.js", "apps/x.js", "/apps/../secret.js"} {
		err := ValidateConsoleAssetPath(p, false)
		if err == nil {
			t.Fatalf("%s: expected error", p)
		}
		if p != "" && err.Error() != "must be a path served by GateDock, like /apps/my-console/console.js" {
			t.Fatalf("%s: %v", p, err)
		}
	}
}

func TestConsolePrefixMatches(t *testing.T) {
	if !ConsolePrefixMatches("/ops", "/ops") || !ConsolePrefixMatches("/ops", "/ops/home") {
		t.Fatal("expected /ops match")
	}
	if ConsolePrefixMatches("/ops", "/opsx") {
		t.Fatal("/opsx must not match /ops")
	}
	if !ConsolePrefixMatches("/", "/anything") {
		t.Fatal("/ matches remaining paths")
	}
}
