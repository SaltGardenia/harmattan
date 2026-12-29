package intake

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestAddRefusesBadInput(t *testing.T) {
	const secret = "ZZSECRETZZ"
	for name, raw := range map[string]string{
		"empty": "", "cut off": `{"id":"` + secret, "not a record": `"` + secret + `"`, "list": `[{"id":"` + secret + `"}]`,
		"empty bundle": `{"resourceType":"Bundle"}`, "entry without record": `{"resourceType":"Bundle","entry":[{"x":"` + secret + `"}]}`,
		"too deep": strings.Repeat(`{"a":`, 100) + "1" + strings.Repeat("}", 100), "very deep": strings.Repeat("[", 5_000_000),
		"too big": strings.Repeat(" ", MaxFile+1), "rubbish after": `{"a":1} ` + secret,
	} {
		var b Batch
		err := b.Add("x.json", []byte(raw))
		if err == nil {
			t.Errorf("%s was accepted", name)
		} else if strings.Contains(err.Error(), secret) {
			t.Errorf("%s: the error repeats the file: %v", name, err)
		}
	}
}

func TestAddReadsManyRecords(t *testing.T) {
	b := Batch{Invented: true}
	if err := b.Add("x.ndjson", []byte("\xef\xbb\xbf{\"resourceType\":\"Patient\"}\n{\"resourceType\":\"Patient\",\"note\":\"}]{[\\\"\"}\n")); err != nil {
		t.Fatal(err)
	}
	if len(b.Records) != 2 || b.Invented || b.Records[1].Name != "x.ndjson, record 2" {
		t.Fatalf("%+v", b)
	}
}

func TestPathsDoesNotFollowLinks(t *testing.T) {
	outside, in := t.TempDir(), t.TempDir()
	target := filepath.Join(outside, "real.json")
	if err := os.WriteFile(target, []byte(`{"resourceType":"Patient"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, filepath.Join(in, "link.json")); err != nil {
		t.Skip("no links here")
	}
	if _, err := Paths([]string{in}); err == nil || !strings.Contains(err.Error(), "link") {
		t.Fatalf("followed a link: %v", err)
	}
	b, err := Paths([]string{outside})
	if err != nil || len(b.Records) != 1 {
		t.Fatalf("%v %v", b, err)
	}
}

func TestCleanRemovesTerminalTricks(t *testing.T) {
	if got := Clean("a\x1b[31m\u202eb"); got != "a?[31m?b" {
		t.Fatalf("%q", got)
	}
}

// A small file can hold millions of tiny records. The limits must act before they are all built.
func TestCrowdedFilesAreRefusedEarly(t *testing.T) {
	const full = MaxFile - 200
	for name, raw := range map[string]string{
		"tiny records": strings.Repeat("{}", full/2),
		"tiny entries": `{"resourceType":"Bundle","entry":[` + strings.Repeat(`{"resource":{}},`, full/16) + `{"resource":{}}]}`,
		"tiny numbers": `{"resourceType":"Patient","x":[` + strings.Repeat("1,", full/2) + `1]}`,
	} {
		var before, after runtime.MemStats
		runtime.ReadMemStats(&before)
		var b Batch
		err := b.Add("x", []byte(raw))
		runtime.ReadMemStats(&after)
		if used := (after.TotalAlloc - before.TotalAlloc) >> 20; err == nil || used > 400 {
			t.Errorf("%s: %v, %d MB", name, err, used)
		}
	}
	b := Batch{Most: 2}
	if err := b.Add("x", []byte(`{}{}`)); err != nil {
		t.Error(err)
	}
	if err := b.Add("y", []byte(`{}`)); err == nil {
		t.Error("took a third record")
	}
	b = Batch{Most: 2}
	if err := b.Add("x", []byte(`{"contained":[{"resourceType":"Patient"},{"resourceType":"Patient"}]}`)); err == nil {
		t.Error("took three records, two of them inside the first")
	}
}
