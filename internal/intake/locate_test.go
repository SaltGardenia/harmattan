package intake

import (
	"encoding/json"
	"strings"
	"testing"
	"unicode/utf16"
)

// cut returns the text a spot marks, counting the way SARIF readers do.
func cut(file string, s Spot) string {
	lines := strings.SplitAfter(file, "\n")
	if s.Line < 1 || s.EndLine > len(lines) {
		return "outside the file"
	}
	var out []uint16
	for n := s.Line; n <= s.EndLine; n++ {
		u := utf16.Encode([]rune(lines[n-1]))
		from, to := 0, len(u)
		if n == s.EndLine {
			to = s.EndColumn - 1
		}
		if n == s.Line {
			from = s.Column - 1
		}
		if from > to || to > len(u) {
			return "outside the line"
		}
		out = append(out, u[from:to]...)
	}
	return string(utf16.Decode(out))
}

func TestLocate(t *testing.T) {
	file := "\ufeff" + `{"id":"first", "gender":"x"}` + "\r\n\n" + `  {
  "note": "😀 ẹ́", "gender": "girl",
  "gender" : "boy",
  "name": [ {"given":["A","B"]},
    {"family": 7} ], "occurrenceDateTime": "2026",
  "a.b": 1, "deep": {"x": {"y": null}}, "big": 1e999
}`
	var b Batch
	if err := b.Add("f", []byte(file)); err != nil || len(b.Docs) != 2 {
		t.Fatal(err, len(b.Docs))
	}
	body := strings.TrimPrefix(file, "\ufeff")
	for doc, wants := range []map[string]string{
		{"gender": `"gender":"x"`, "": "{", "birthDate": "{"},
		{
			"": "{", "gender": `"gender" : "boy"`, "note": `"note": "😀 ẹ́"`, "name": `"name"`, "name[0]": "{", "name[0].given[1]": `"B"`,
			"name[1].family": `"family": 7`, "name[1].family.sub[3]": `"family": 7`, "name[9]": `"name"`, "name[1].given": "{",
			"occurrence": `"occurrenceDateTime": "2026"`, "deep.x.y": `"y": null`, "deep:slice.x": `"x"`, "big": `"big": 1e999`, "nothing[2].here": "{",
		},
	} {
		var paths []string
		for p := range wants {
			paths = append(paths, p)
		}
		for i, s := range b.Docs[doc].Locate(paths) {
			if got := cut(body, s); got != wants[paths[i]] {
				t.Errorf("record %d, %q: %q, want %q (%+v)", doc+1, paths[i], got, wants[paths[i]], s)
			}
		}
	}
}

func FuzzLocate(f *testing.F) {
	f.Add([]byte(`{"a":[1,{"b":"é"}]}`+"\n"+`{"a":2}`), "a[1].b")
	f.Add([]byte("{\"a\":{\"a\":1},\r\n\"a\":[]}"), "a.a[0]:x")
	f.Fuzz(func(t *testing.T, raw []byte, path string) {
		var b Batch
		if b.Add("f", raw) != nil {
			return
		}
		for _, d := range b.Docs {
			for _, s := range d.Locate([]string{path, "", path + "[0]"}) {
				if s.Line < 1 || s.Column < 1 || s.EndLine < s.Line || (s.EndLine == s.Line && s.EndColumn < s.Column) {
					t.Fatalf("%+v", s)
				}
			}
			if !json.Valid(d.Raw) {
				t.Fatal("a record was cut in the wrong place")
			}
		}
	})
}
