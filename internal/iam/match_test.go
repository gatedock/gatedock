package iam

import "testing"

func TestMatchPath(t *testing.T) {
	cases := []struct {
		grant, req string
		want       bool
	}{
		{"/*", "/anything", true},
		{"/*", "/Accounting/800101", true},
		{"/Accounting/*", "/Accounting", true},
		{"/Accounting/*", "/Accounting/800101", true},
		{"/Accounting/*", "/Accounting/800101/Edit", true},
		{"/Accounting/*", "/Networking/1", false},
		{"/Accounting/800101", "/Accounting/800101", true},
		{"/Accounting/800101", "/Accounting/800102", false},
		{"/Accounting/800101", "/Accounting/800101/x", false},
		{"/IPAM/Networks/*", "/IPAM/Networks/list", true},
		{"/IPAM/Networks/*", "/IPAM/MACPools/1", false},
		{"*", "/foo", true},
		{"/Routes/ipam/*", "/Routes/ipam/IPAM/Networks/foo", true},
	}
	for _, tc := range cases {
		if got := MatchPath(tc.grant, tc.req); got != tc.want {
			t.Errorf("MatchPath(%q,%q)=%v want %v", tc.grant, tc.req, got, tc.want)
		}
	}
}

func TestMatchAnyRoutes(t *testing.T) {
	grants := []EffectiveGrant{
		{Path: "/Routes/ipam/IPAM/Networks/*", AppID: "ipam", Category: "Routes"},
		{Path: "/Routes/audit/*", AppID: "audit", Category: "Routes"},
	}
	if !MatchAnyRoutes(grants, "ipam", "/IPAM/Networks/foo") {
		t.Fatal("expected networks access")
	}
	if MatchAnyRoutes(grants, "ipam", "/IPAM/MACPools/foo") {
		t.Fatal("did not expect mac pools access")
	}
	if !MatchAnyRoutes(grants, "audit", "/audit/events") {
		t.Fatal("expected audit match")
	}
}

func TestComposeAndValidatePath(t *testing.T) {
	if got := ComposePath("iam", "Routes", "/*"); got != "/Routes/iam/*" {
		t.Fatalf("compose routes: %s", got)
	}
	if got := ComposePath("*", "*", "/*"); got != "/*" {
		t.Fatalf("compose star: %s", got)
	}
	if err := ValidateResolvedPath("/Accounting/{id}"); err == nil {
		t.Fatal("expected brace rejection")
	}
	if err := ValidateResolvedPath("/Accounting/800101"); err != nil {
		t.Fatal(err)
	}
}

func TestScopesAllowIntersection(t *testing.T) {
	if !ScopesAllow(nil, "/Routes/iam") {
		t.Fatal("nil scopes are unscoped")
	}
	if ScopesAllow([]string{"/Routes/calc-api/Calc/*"}, "/Routes/iam") {
		t.Fatal("scope ceiling should deny iam")
	}
	if !ScopesAllow([]string{"/Routes/calc-api/*"}, "/Routes/calc-api/Calc/x") {
		t.Fatal("scope should allow calc")
	}
}
