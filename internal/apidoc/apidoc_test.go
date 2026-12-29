package apidoc

import (
	"bytes"
	"flag"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

var update = flag.Bool("update", false, "write docs/api.md again")

func TestDocumentIsCurrent(t *testing.T) {
	const path = "../../docs/api.md"
	want := Markdown()
	if *update {
		if err := os.WriteFile(path, want, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	got, err := os.ReadFile(path)
	if err != nil || !bytes.Equal(got, want) {
		t.Fatal("docs/api.md is behind the contracts; run go test ./internal/apidoc -update")
	}
}

func TestPages(t *testing.T) {
	for _, n := range Names {
		w := httptest.NewRecorder()
		Page(n, nil)(w, nil)
		if s := w.Body.String(); strings.Contains(s, "ZgotmplZ") || strings.Contains(s, "<script>") || !strings.Contains(s, "Shapes") {
			t.Errorf("%s: a bad page", n)
		}
	}
}

func TestEverythingIsExplained(t *testing.T) {
	for _, n := range Names {
		d := read(n)
		for _, c := range d.Calls {
			if c.Summary == "" || len(c.Gives) == 0 {
				t.Errorf("%s %s is not explained", c.Method, c.Path)
			}
		}
		for _, s := range d.Shapes {
			if s.About == "" {
				t.Errorf("%s: %s is not explained", n, s.Name)
			}
		}
	}
}
