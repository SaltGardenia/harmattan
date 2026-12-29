package packs

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

// The weekly check compares the national guides with seen.txt, so the edition built in here must be on it.
func TestTheEditionWeHoldWasSeen(t *testing.T) {
	seen, err := os.ReadFile("ng/seen.txt")
	if err != nil {
		t.Fatal(err)
	}
	how, err := os.ReadFile("ng/core.py")
	if err != nil {
		t.Fatal(err)
	}
	m := regexp.MustCompile(`(?m)^COMMIT = "([0-9a-f]{40})"`).FindSubmatch(how)
	if m == nil || !strings.Contains(string(seen), " published "+string(m[1])+"\n") {
		t.Error("ng/seen.txt does not name the commit that ng/core.py builds from")
	}
	line := regexp.MustCompile(`^[\w.-]+/[\w.-]+ [\w./-]+ [0-9a-f]{40}$`)
	for l := range strings.Lines(string(seen)) {
		if l = strings.TrimSpace(l); l != "" && l[0] != '#' && !line.MatchString(l) {
			t.Errorf("ng/seen.txt: %q is not a repository, a branch and a commit", l)
		}
	}
}
