package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func TestNewCommandsRefuse(t *testing.T) {
	dir, rec := t.TempDir(), write(t, map[string]any{"resourceType": "Patient"})
	for _, args := range [][]string{
		{"simulate"}, {"simulate", "http://127.0.0.1:1/fhir"}, {"simulate", "http://127.0.0.1:1/fhir", "--test-system"}, {"simulate", "http://127.0.0.1:1/fhir", "--test-system", "--seed", "0"},
		{"simulate", "http://127.0.0.1:1/fhir", "--test-system", "--seed", "x"}, {"test", "http://127.0.0.1:1/fhir", "--test-system", "--seed", "1"}, {"simulate", "http://x", "--pack", "../../packs/example/outreach.json"},
		{"practice", "x"}, {"practice", "--json"}, {"practice", "--in-front-of", "http://127.0.0.1:1/fhir"}, {"practice", "--in-front-of", "http://a:b@127.0.0.1:1/fhir", "--test-system"}, {"practice", "--in-front-of", "ftp://x", "--test-system"}, {"receive", "--in-front-of", "http://x"},
		{"serve", "--listen", "0.0.0.0:0"}, {"serve", "--shared", filepath.Join(dir, "none")}, {"serve", "--shared", dir}, {"serve", "--shared", dir, "--listen", "0.0.0.0:0"},
		{"users"}, {"users", "add", "amina", "--data", dir}, {"users", "fly", "amina", "--data", dir}, {"history"}, {"backup", "x.tar.gz"}, {"backup", filepath.Join(dir, "x.tar.gz"), "--data", dir}, {"restore", rec, "--data", filepath.Join(dir, "new")},
		{"compare", rec}, {"compare", rec, rec}, {"guides", rec}, {"guides", rec, rec},
	} {
		if got, out, errs := call(args...); got != unable {
			t.Errorf("%v: %d %s%s", args, got, out, errs)
		}
	}
	if left, _ := os.ReadDir(dir); len(left) != 0 {
		t.Error("a refused command left files", left)
	}
}

func TestSharedCommands(t *testing.T) {
	dir := t.TempDir()
	code, pass, _ := call("users", "add", "amina", "--role", "manager", "--data", dir)
	if code != passed || len(strings.TrimSpace(pass)) != 26 {
		t.Fatal(code, pass)
	}
	file, to := filepath.Join(t.TempDir(), "b.tar.gz"), filepath.Join(t.TempDir(), "new")
	for _, args := range [][]string{{"users", "role", "amina", "--role", "checker", "--data", dir}, {"backup", file, "--data", dir}, {"restore", file, "--data", to}} {
		if code, _, errs := call(args...); code != passed {
			t.Fatal(args, errs)
		}
	}
	if code, _, _ := call("backup", file, "--data", dir); code != unable {
		t.Error("a backup wrote over another")
	}
	if _, out, _ := call("users", "--data", to); out != "checker  amina\n" {
		t.Errorf("%q", out)
	}
	if _, out, _ := call("history", "--data", to); strings.Count(out, "\n") != 2 || strings.Contains(out, strings.TrimSpace(pass)) {
		t.Error(out)
	}
}

// Every answer printed for students must be the answer the tool gives.
func TestExercises(t *testing.T) {
	const at = "../../docs/exercises/"
	raw, err := os.ReadFile(at + "answers.md")
	if err != nil {
		t.Fatal(err)
	}
	rows := regexp.MustCompile("(?m)^\\| `([^`]+)` \\| (\\w+) \\| ([A-Z0-9-]+) \\|$").FindAllStringSubmatch(string(raw), -1)
	files, _ := filepath.Glob(at + "*.json")
	if len(rows) != 5 || len(files) != len(rows) {
		t.Fatal(len(rows), "answers for", len(files), "files")
	}
	for _, r := range rows {
		_, out, _ := call("check", at+r[1], "--as-of", "2026-12-28", "--json")
		var got struct {
			Causes []struct{ Code, Answer string }
		}
		if json.Unmarshal([]byte(out), &got) != nil || len(got.Causes) != 1 || got.Causes[0].Answer != r[2] || got.Causes[0].Code != r[3] {
			t.Errorf("%s says %s %s, the tool says %+v", r[1], r[2], r[3], got.Causes)
		}
	}
}

func TestCompareRuns(t *testing.T) {
	save := func(born string) string {
		dir := t.TempDir()
		t.Chdir(dir)
		raw, _ := json.Marshal(map[string]any{"resourceType": "Patient", "birthDate": born})
		if err := os.WriteFile("p.json", raw, 0o600); err != nil {
			t.Fatal(err)
		}
		_, out, _ := call("check", "p.json", "--as-of", "2026-12-28", "--json")
		if err := os.WriteFile("r.json", []byte(out), 0o600); err != nil {
			t.Fatal(err)
		}
		return filepath.Join(dir, "r.json")
	}
	bad, good := save("2031-01-01"), save("1990-01-01")
	if code, out, _ := call("compare", bad, good); code != passed || !strings.HasPrefix(out, "1 fixed, 0 new") {
		t.Error(code, out)
	}
	if code, out, _ := call("compare", good, bad); code != problems || !strings.HasPrefix(out, "0 fixed, 1 new") {
		t.Error(code, out)
	}
}

func TestFacilityPack(t *testing.T) {
	dose := map[string]any{"resourceType": "Immunization", "location": map[string]any{"identifier": map[string]any{"system": "https://facilities.example.org", "value": "12"}}}
	if _, out, errs := call("check", write(t, dose), "--pack", "../../packs/example/facility-number.json"); !strings.Contains(out, "EXB-FAC-001") {
		t.Error(out, errs)
	}
}
