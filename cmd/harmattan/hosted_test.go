package main

import (
	"os"
	"strings"
	"testing"
)

// One setting turns the image into a team page, so any platform that runs containers can host it.
func TestHostedSettings(t *testing.T) {
	get := func(m map[string]string) func(string) string { return func(n string) string { return m[n] } }
	h, err := hosted(get(map[string]string{firstPassword: "x"}))
	if err != nil || h != (hosting{team: "/data", listen: "0.0.0.0:4880"}) {
		t.Error(h, err)
	}
	h, err = hosted(get(map[string]string{firstPassword + "_FILE": "x", "PORT": "8080", "HARMATTAN_DATA": "/mnt/data", "HARMATTAN_PAGE_HOST": "https://Check.example.org/"}))
	if err != nil || h != (hosting{team: "/mnt/data", listen: "0.0.0.0:8080", name: "check.example.org"}) {
		t.Error(h, err)
	}
	if h, err = hosted(get(map[string]string{"PORT": "8080"})); err != nil || h.team != "" {
		t.Error("it opened to a network without a password", h, err)
	}
	for _, port := range []string{"x", "0", "70000", "80:1"} {
		if _, err := hosted(get(map[string]string{firstPassword: "x", "PORT": port})); err == nil {
			t.Error("took the port", port)
		}
	}
}

func TestHostedNeedsAStrongPassword(t *testing.T) {
	dir := t.TempDir()
	t.Setenv(firstPassword, "letmein")
	t.Setenv("HARMATTAN_DATA", dir)
	t.Setenv("PORT", "1")
	if code, _, errs := call("serve", "--in-container"); code != unable || !strings.Contains(errs, "32 characters") {
		t.Error(code, errs)
	}
	if left, _ := os.ReadDir(dir); len(left) != 0 {
		t.Error("it made a user anyway")
	}
}

// Behind a platform's HTTPS the address people open has no port and starts with https.
func TestTheAddressPeopleOpen(t *testing.T) {
	for _, c := range []struct {
		name       string
		tls, plain bool
		want       string
	}{
		{"", false, false, "http://localhost:4880"},
		{"", false, true, "http://localhost:4880"},
		{"check.example.org", true, false, "https://check.example.org:4880"},
		{"check.example.org", false, true, "https://check.example.org"},
	} {
		if got := address(c.name, 4880, c.tls, c.plain); got != c.want {
			t.Error(got, "not", c.want)
		}
	}
}
