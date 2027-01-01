package slug

import (
	"strings"
	"testing"
)

func TestValidateAcceptsSlugs(t *testing.T) {
	ok63 := "a" + strings.Repeat("b", 62)
	accepted := []string{
		"a",
		"wiki",
		"rc-east",
		"object-store",
		"user-context",
		"api-user",
		"a.b",
		"a1",
		"calc-api",
		"fixture-mounted",
		ok63,
	}
	for _, value := range accepted {
		if err := Validate(value); err != nil {
			t.Fatalf("accepted %q: %v", value, err)
		}
	}
}

func TestValidateRejectsInvalidSlugs(t *testing.T) {
	tooLong := "a" + strings.Repeat("b", 63)
	cases := []struct {
		value string
		want  string
	}{
		{"", "lowercase slug"},
		{"Wiki", "lowercase"},
		{"wiki:admin", "colon"},
		{"wiki..east", "consecutive"},
		{"wiki--east", "consecutive"},
		{"wiki.-east", "consecutive"},
		{".wiki", "start with a lowercase letter"},
		{"-wiki", "start with a lowercase letter"},
		{"wiki.", "start or end"},
		{"wiki-", "start or end"},
		{"1wiki", "start with a lowercase letter"},
		{"wiki_east", "lowercase slug"},
		{"wiki east", "lowercase slug"},
		{tooLong, "63 characters"},
	}
	for _, tc := range cases {
		err := Validate(tc.value)
		if err == nil {
			t.Fatalf("expected reject %q", tc.value)
		}
		if !strings.Contains(err.Error(), tc.want) {
			t.Fatalf("%q: got %q want substring %q", tc.value, err.Error(), tc.want)
		}
	}
}

func TestValidateAppIDRejectsReserved(t *testing.T) {
	for _, id := range ReservedAppIDs() {
		if err := Validate(id); err != nil {
			t.Fatalf("reserved id %q should still be a slug: %v", id, err)
		}
		if err := ValidateAppID(id); err == nil {
			t.Fatalf("expected reserved reject %q", id)
		}
	}
	if err := ValidateAppID("wiki"); err != nil {
		t.Fatal(err)
	}
}
