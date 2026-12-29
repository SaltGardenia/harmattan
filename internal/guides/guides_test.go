package guides

import (
	"archive/tar"
	"compress/gzip"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type m = map[string]any

func sd(url, kind string, parts ...m) m {
	return m{"resourceType": "StructureDefinition", "kind": "resource", "derivation": "constraint", "url": url, "type": kind, "title": kind + " profile", "snapshot": m{"element": parts}}
}

func el(id string, min int, max string, more m) m {
	e := m{"id": id, "path": id, "min": min, "max": max}
	for k, v := range more {
		e[k] = v
	}
	return e
}

func folder(t *testing.T, list ...m) *Guide {
	t.Helper()
	dir := t.TempDir()
	for i, x := range list {
		raw, _ := json.Marshal(x)
		if err := os.WriteFile(filepath.Join(dir, string(rune('a'+i))+".json"), raw, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	g, err := Read(dir)
	if err != nil {
		t.Fatal(err)
	}
	return g
}

func TestCompare(t *testing.T) {
	bind := func(set, how string) m { return m{"binding": m{"strength": how, "valueSet": set}} }
	a := folder(t, sd("u1", "Patient", el("Patient", 0, "*", nil), el("Patient.name", 0, "*", nil), el("Patient.birthDate", 1, "1", nil), el("Patient.photo", 0, "1", nil), el("Patient.gender", 0, "1", bind("s1", "required")),
		el("Patient.contact", 0, "*", nil), el("Patient.active", 0, "1", bind("s1", "example"))),
		m{"resourceType": "CodeSystem", "url": "c", "title": "Codes", "concept": []m{{"code": "x", "concept": []m{{"code": "y"}}}}}, sd("u9", "Group", el("Group", 0, "*", nil)))
	b := folder(t, sd("u1", "Patient", el("Patient", 0, "*", nil), el("Patient.name", 1, "*", m{"mustSupport": true}), el("Patient.birthDate", 0, "1", nil), el("Patient.photo", 0, "0", nil), el("Patient.gender", 0, "1", bind("s2|1", "required")),
		el("Patient.contact", 0, "*", nil), el("Patient.active", 0, "1", bind("s2", "example")), el("Patient.contact.x", 1, "1", nil), el("Patient.identifier:nin", 1, "1", nil)),
		m{"resourceType": "CodeSystem", "url": "c", "title": "Codes", "concept": []m{{"code": "x"}, {"code": "z"}}})
	r := Compare(a, b)
	var got []string
	for _, c := range r.Changes {
		got = append(got, c.Part+": "+c.What)
	}
	want := []string{"Patient.name: now required", "Patient.name: now must be supported", "Patient.birthDate: no longer required", "Patient.photo: now forbidden", "Patient.gender: codes come from s2 (required), was s1 (required)", "Patient.identifier:nin: newly asked for", "y: code removed", "z: code added"}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("got\n%s", strings.Join(got, "\n"))
	}
	if len(r.Alone) != 1 || !strings.Contains(r.Alone[0], "Group") {
		t.Error(r.Alone)
	}
	if r := Compare(a, a); len(r.Changes)+len(r.Alone) != 0 {
		t.Error("a guide differs from itself", r)
	}
	// Another guide, with its own addresses, is paired by the kind of record, but never by guessing.
	other := folder(t, sd("v1", "Patient", el("Patient", 0, "*", nil), el("Patient.name", 1, "*", nil)))
	if r := Compare(a, other); r.Compared != 1 {
		t.Error(r.Compared)
	}
	two := folder(t, sd("v1", "Patient", el("Patient", 0, "*", nil)), sd("v2", "Patient", el("Patient", 0, "*", nil)))
	if r := Compare(a, two); r.Compared != 0 || len(r.Alone) != 4 {
		t.Error("it guessed between two profiles", r)
	}
}

func TestPackage(t *testing.T) {
	at := filepath.Join(t.TempDir(), "p.tgz")
	f, _ := os.Create(at)
	z := gzip.NewWriter(f)
	w := tar.NewWriter(z)
	for name, v := range map[string]any{"package/package.json": m{"name": "ng.test", "version": "1.0"}, "package/a.json": sd("u1", "Patient", el("Patient", 0, "*", nil)), "package/example/b.json": sd("u2", "Patient", el("Patient", 0, "*", nil))} {
		raw, _ := json.Marshal(v)
		_ = w.WriteHeader(&tar.Header{Name: name, Size: int64(len(raw)), Mode: 0o600})
		_, _ = w.Write(raw)
	}
	_, _, _ = w.Close(), z.Close(), f.Close()
	g, err := Read(at)
	if err != nil || g.Name != "ng.test 1.0" || len(g.profiles) != 1 {
		t.Fatal(g, err)
	}
	raw, _ := os.ReadFile(at)
	cut := filepath.Join(t.TempDir(), "cut.tgz")
	_ = os.WriteFile(cut, raw[:len(raw)/2], 0o600)
	for _, bad := range []string{cut, "nowhere", t.TempDir()} {
		if _, err := Read(bad); err == nil {
			t.Error("read", bad)
		}
	}
}
