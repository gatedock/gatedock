package navlabel

import (
	"strings"
	"testing"
)

func TestApplySubstitutionPrefixSuffixBothAndReplace(t *testing.T) {
	html, text := Apply("", "Phones")
	if html != "Phones" || text != "Phones" {
		t.Fatalf("empty override: html=%q text=%q", html, text)
	}

	html, text = Apply("RC East — {label}", "Phones")
	if html != "RC East — Phones" || text != "RC East — Phones" {
		t.Fatalf("prefix: html=%q text=%q", html, text)
	}

	html, text = Apply("{label} (dev)", "Phones")
	if html != "Phones (dev)" || text != "Phones (dev)" {
		t.Fatalf("suffix: html=%q text=%q", html, text)
	}

	html, text = Apply("East {label} west", "Phones")
	if html != "East Phones west" || text != "East Phones west" {
		t.Fatalf("both: html=%q text=%q", html, text)
	}

	html, text = Apply(`{label}<sup style="color: red;">dev</sup>`, "Phones")
	if !strings.Contains(html, "Phones") || !strings.Contains(html, "<sup") || !strings.Contains(html, "dev") {
		t.Fatalf("styled suffix html=%q", html)
	}
	if !strings.Contains(strings.ToLower(html), "color:") {
		t.Fatalf("expected color style to survive, html=%q", html)
	}
	if text != "Phonesdev" {
		t.Fatalf("plain text should strip tags, got %q", text)
	}

	html, text = Apply("Directory", "Phones")
	if html != "Directory" || text != "Directory" {
		t.Fatalf("replace: html=%q text=%q", html, text)
	}
}

func TestApplyEscapesMetadataLabel(t *testing.T) {
	html, text := Apply("{label}<sup>dev</sup>", `A <B> & C`)
	if strings.Contains(html, "<B>") {
		t.Fatalf("metadata label must be escaped, html=%q", html)
	}
	if !strings.Contains(html, "A &lt;B&gt; &amp; C") {
		t.Fatalf("escaped label missing, html=%q", html)
	}
	if text != "A <B> & Cdev" {
		t.Fatalf("plain text=%q", text)
	}
}

func TestSanitizeStripsXSS(t *testing.T) {
	cases := []string{
		`<script>alert(1)</script>{label}`,
		`{label}<img src=x onerror=alert(1)>`,
		`{label}<sup onclick="alert(1)">dev</sup>`,
		`<a href="javascript:alert(1)">{label}</a>`,
		`{label}<sup style="background: url(javascript:alert(1))">dev</sup>`,
		`{label}<span style="color: expression(alert(1))">x</span>`,
		`{label}<span style="color: red; background: url(https://evil.example)">x</span>`,
		`<!--{label}--><sup>dev</sup>`,
		`{label}<iframe src="https://evil.example"></iframe>`,
	}
	for _, in := range cases {
		got := SanitizeHTML(in)
		lower := strings.ToLower(got)
		for _, bad := range []string{"<script", "onerror", "onclick", "javascript:", "<img", "<a ", "<iframe", "url(", "expression", "<!--"} {
			if strings.Contains(lower, bad) {
				t.Errorf("SanitizeHTML(%q) still contains %q: %q", in, bad, got)
			}
		}
	}

	html, _ := Apply(`{label}<sup style="color: red;">dev</sup><script>alert(1)</script>`, "Phones")
	if strings.Contains(strings.ToLower(html), "script") {
		t.Fatalf("applied label still has script: %q", html)
	}
	if !strings.Contains(html, "Phones") || !strings.Contains(html, "dev") {
		t.Fatalf("safe markup lost: %q", html)
	}
}

func TestNormalizeLengthAndEmpty(t *testing.T) {
	got, err := Normalize("  ")
	if err != nil || got != "" {
		t.Fatalf("empty: %q %v", got, err)
	}
	long := strings.Repeat("a", MaxLen+1)
	if _, err := Normalize(long); err == nil {
		t.Fatal("expected length error")
	}
	got, err = Normalize(`{label}<sup style="color: red;">dev</sup>`)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(got, "{label}") || !strings.Contains(got, "dev") {
		t.Fatalf("normalized=%q", got)
	}
}

func TestAllowedTagsAndStyles(t *testing.T) {
	in := `{label}<sup style="color: red;">dev</sup> <small style="opacity: 0.8">x</small> <mark>m</mark>`
	got := SanitizeHTML(in)
	for _, want := range []string{"<sup", "<small", "<mark", "color:", "opacity:"} {
		if !strings.Contains(strings.ToLower(got), strings.ToLower(want)) && !strings.Contains(got, want) {
			t.Errorf("missing %q in %q", want, got)
		}
	}
	stripped := SanitizeHTML(`<div style="color: red">{label}</div>`)
	if strings.Contains(stripped, "<div") {
		t.Fatalf("div should be stripped: %q", stripped)
	}
}
