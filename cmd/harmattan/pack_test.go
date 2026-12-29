package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPacks(t *testing.T) {
	const pack = "../../packs/example/outreach.json"
	say := func(args ...string) (int, string) {
		var out, errs bytes.Buffer
		code := run(args, &out, &errs)
		return code, out.String() + errs.String()
	}
	dir := t.TempDir()
	rec := filepath.Join(dir, "p.json")
	if err := os.WriteFile(rec, []byte(`{"resourceType":"Patient","meta":{"tag":[{"code":"HTEST"}]},"name":[{"family":"ZZ","given":["ZZ"]}]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	_, plain := say("version")
	_, with := say("version", "--pack", pack)
	id := strings.TrimSpace(with[strings.LastIndex(with, "id ")+3:])
	if len(id) != 16 || strings.Contains(plain, id) {
		t.Fatal(plain, with)
	}
	if code, s := say("check", rec, "--pack="+pack, "--rules-id", id, "--as-of", "2026-12-28"); code == unable || !strings.Contains(s, "EXA-PHONE-001") || !strings.Contains(s, "set by example-outreach 1.0.0") || !strings.Contains(s, id) || strings.Contains(s, "ZZ") {
		t.Error(code, s)
	}
	if code, s := say("check", rec, "--rules-id", id); code != unable || !strings.Contains(s, "not the rules you asked for") {
		t.Error(code, s)
	}
	for _, args := range [][]string{{"test", "http://x", "--pack", pack}, {"receive", "--pack", pack}, {"try", "--pack", pack}, {"check", rec, "--pack"}, {"check", rec, "--pack", dir + "/none"}, {"check", rec, "--pack", rec}, {"--pack", pack}, {"rules", "--rules-id="}} {
		if code, s := say(args...); code != unable {
			t.Error(args, code, s)
		}
	}
	if _, s := say("explain", "exa-phone-001", "--pack", pack); !strings.Contains(s, "not by Harmattan") {
		t.Error(s)
	}
	_, saved := say("rules", "--json")
	before := filepath.Join(dir, "before.json")
	if err := os.WriteFile(before, []byte(saved), 0o600); err != nil {
		t.Fatal(err)
	}
	if code, s := say("rules", "--compare", before); code != passed || !strings.Contains(s, "Nothing changed") {
		t.Error(code, s)
	}
	if _, s := say("rules", "--compare", before, "--pack", pack); !strings.Contains(s, "added    EXA-PHONE-001") || !strings.Contains(s, "answer from flag to reject") {
		t.Error(s)
	}
	if code, _ := say("rules", "--compare", rec); code != unable {
		t.Error("a file that is not a saved list was read")
	}
	if code, s := say("version"); code != passed || s != plain {
		t.Error("a pack stayed after its run", s)
	}
}
