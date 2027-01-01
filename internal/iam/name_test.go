package iam

import (
	"strings"
	"testing"
	"unicode/utf8"
)

func TestNormalizePrincipalNameAcceptsSSOAndSpecials(t *testing.T) {
	accepted := []string{
		`cn=Smith\, John,ou=groups,dc=example,dc=edu`,
		`urn:mace:example.edu:group:staff`,
		`Helpdesk Tier 1`,
		`Ops "quoted"`,
		`back\slash`,
		`<>&;$'{}`,
		`=HYPERLINK("x")`,
		`<img src=x onerror=alert(1)>'"\=HYPERLINK("x")`,
		`voip:admin`,
		`  padded  `,
	}
	for _, in := range accepted {
		got, err := NormalizePrincipalName(in)
		if err != nil {
			t.Fatalf("accepted %q: %v", in, err)
		}
		want := strings.TrimSpace(in)
		if got != want {
			t.Fatalf("normalize %q: got %q want %q", in, got, want)
		}
	}
}

func TestNormalizePrincipalNameNFC(t *testing.T) {
	decomposed := "Cafe\u0301"
	got, err := NormalizePrincipalName(decomposed)
	if err != nil {
		t.Fatal(err)
	}
	if got != "Café" {
		t.Fatalf("NFC: got %q", got)
	}
}

func TestNormalizePrincipalNameRejectsControlAndBidi(t *testing.T) {
	rejected := []string{
		"",
		"   ",
		"line\nbreak",
		"tab\there",
		"nul\x00byte",
		"zwsp\u200bname",
		"rtl\u202ename",
		"lri\u2066name",
		"bom\ufeffname",
		"nbsp\u00a0name",
	}
	for _, in := range rejected {
		if _, err := NormalizePrincipalName(in); err == nil {
			t.Fatalf("expected reject %q", in)
		}
	}
}

func TestNormalizePrincipalNameLength(t *testing.T) {
	ok := strings.Repeat("a", MaxPrincipalNameLen)
	if _, err := NormalizePrincipalName(ok); err != nil {
		t.Fatal(err)
	}
	tooLong := strings.Repeat("a", MaxPrincipalNameLen+1)
	if _, err := NormalizePrincipalName(tooLong); err == nil {
		t.Fatal("expected 512 limit")
	}
	if utf8.RuneCountInString(ok) != MaxPrincipalNameLen {
		t.Fatal("fixture length")
	}
}

func TestNormalizeCustomRoleName(t *testing.T) {
	got, err := NormalizeCustomRoleName("  helpdesk-tier-1  ")
	if err != nil || got != "helpdesk-tier-1" {
		t.Fatalf("got %q %v", got, err)
	}
	for _, name := range []string{"Helpdesk", "helpdesk:ops", "helpdesk..ops", "helpdesk.", strings.Repeat("a", 64)} {
		if _, err := NormalizeCustomRoleName(name); err == nil {
			t.Fatalf("expected reject %q", name)
		}
	}
}

func TestCustomRoleUsesAppPrefix(t *testing.T) {
	if _, ok := CustomRoleUsesAppPrefix("helpdesk", []string{"voip"}); ok {
		t.Fatal("plain name")
	}
	if prefix, ok := CustomRoleUsesAppPrefix("voip:admin", []string{"voip"}); !ok || prefix != "voip" {
		t.Fatalf("existing app prefix: %q %v", prefix, ok)
	}
	if _, ok := CustomRoleUsesAppPrefix("iam:ops", nil); !ok {
		t.Fatal("reserved iam prefix")
	}
	if _, ok := CustomRoleUsesAppPrefix("VOIP:admin", []string{"voip"}); !ok {
		t.Fatal("prefix match is case-insensitive")
	}
	if _, ok := CustomRoleUsesAppPrefix("other:admin", []string{"voip"}); ok {
		t.Fatal("unrelated prefix should be allowed")
	}
}

func TestNamesEqualFold(t *testing.T) {
	if !NamesEqualFold("IT-Admins", "it-admins") {
		t.Fatal("expected case-insensitive match")
	}
}
