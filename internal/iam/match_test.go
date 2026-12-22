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
	}
	for _, tc := range cases {
		if got := MatchPath(tc.grant, tc.req); got != tc.want {
			t.Errorf("MatchPath(%q,%q)=%v want %v", tc.grant, tc.req, got, tc.want)
		}
	}
}

func TestMatchAnyRoutes(t *testing.T) {
	grants := []EffectiveGrant{
		{AppID: "ipam", Category: "Routes", Path: "/IPAM/Networks/*"},
		{AppID: "*", Category: "Routes", Path: "/audit/*"},
	}
	if !MatchAnyRoutes(grants, "ipam", "/IPAM/Networks/foo") {
		t.Fatal("expected networks access")
	}
	if MatchAnyRoutes(grants, "ipam", "/IPAM/MACPools/foo") {
		t.Fatal("did not expect mac pools access")
	}
	if !MatchAnyRoutes(grants, "audit", "/audit/events") {
		t.Fatal("expected wildcard app match")
	}
}
