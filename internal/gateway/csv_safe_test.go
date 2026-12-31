package gateway

import "testing"

func TestCSVSafeCellNeutralizesFormulas(t *testing.T) {
	cases := map[string]string{
		"":                             "",
		"admin":                        "admin",
		"=HYPERLINK(\"x\")":            "'=HYPERLINK(\"x\")",
		"+1+1":                         "'+1+1",
		"-2":                           "'-2",
		"@SUM(A1)":                     "'@SUM(A1)",
		"\tcmd":                        "'\tcmd",
		"\rcmd":                        "'\rcmd",
		`<img src=x onerror=alert(1)>`: `<img src=x onerror=alert(1)>`,
	}
	for in, want := range cases {
		if got := csvSafeCell(in); got != want {
			t.Fatalf("csvSafeCell(%q)=%q want %q", in, got, want)
		}
	}
}

func TestHeaderSafeStripsControls(t *testing.T) {
	if got := headerSafe("alice\r\nX-Injected: 1"); got != "aliceX-Injected: 1" {
		t.Fatalf("got %q", got)
	}
}
