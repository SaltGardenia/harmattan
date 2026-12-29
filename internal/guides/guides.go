// Package guides shows how two FHIR guides differ: what each asks of a record, and the codes each lists.
// It says what changed, never which guide is right.
package guides

import (
	"archive/tar"
	"bytes"
	"cmp"
	"compress/gzip"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
)

const (
	mostFile  = 32 << 20
	mostAll   = 512 << 20
	mostFiles = 20_000
)

// Guide is what we read from one package.
type Guide struct {
	Name     string
	profiles map[string]profile // by address
	codes    map[string]list
}

type profile struct {
	url, kind, title string
	parts            map[string]element
	order            []string
}

type element struct {
	Min      int
	Max      string
	Must     bool
	Types    string
	Binding  string
	Strength string
	Fixed    string
}

type list struct {
	title string
	codes map[string]bool
	order []string
	whole bool // the guide says the list is complete
}

// Read takes a FHIR package (.tgz) or a folder of its files.
func Read(at string) (*Guide, error) {
	g := &Guide{profiles: map[string]profile{}, codes: map[string]list{}}
	info, err := os.Stat(at)
	if err != nil {
		return nil, errors.New("there is no such file or folder")
	}
	if info.IsDir() {
		err = g.folder(at)
	} else {
		err = g.pack(at)
	}
	if err != nil {
		return nil, err
	}
	if len(g.profiles)+len(g.codes) == 0 {
		return nil, errors.New("it holds no FHIR profiles or code lists")
	}
	return g, nil
}

func (g *Guide) folder(at string) error {
	n := 0
	return filepath.WalkDir(at, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return errors.New("part of the folder cannot be read")
		}
		if d.IsDir() && d.Name() == "example" { // examples are not what the guide asks for
			return filepath.SkipDir
		}
		if !d.Type().IsRegular() || filepath.Ext(p) != ".json" {
			return nil
		}
		if n++; n > mostFiles {
			return errors.New("it holds too many files")
		}
		f, err := os.Open(p)
		if err != nil {
			return errors.New("a file cannot be opened")
		}
		defer f.Close()
		return g.add(f)
	})
}

func (g *Guide) pack(at string) error {
	f, err := os.Open(at)
	if err != nil {
		return errors.New("it cannot be opened")
	}
	defer f.Close()
	z, err := gzip.NewReader(f)
	if err != nil {
		return errors.New("it is not a FHIR package (.tgz)")
	}
	t := tar.NewReader(io.LimitReader(z, mostAll))
	for n := 0; ; n++ {
		h, err := t.Next()
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil || n > mostFiles {
			return errors.New("the package is damaged or too large")
		}
		if h.Typeflag == tar.TypeReg && path.Dir(path.Clean(h.Name)) == "package" && path.Ext(h.Name) == ".json" {
			if err := g.add(t); err != nil {
				return err
			}
		}
	}
}

type concept struct {
	Code    string
	Concept []concept
}

func (g *Guide) add(r io.Reader) error {
	raw, err := io.ReadAll(io.LimitReader(r, mostFile+1))
	if err != nil || len(raw) > mostFile {
		return errors.New("a file is damaged or over 32 MB")
	}
	var x struct {
		ResourceType, Name, Version, URL, Title, Type, Kind, Derivation, Content string
		Snapshot                                                                 struct{ Element []json.RawMessage }
		Concept                                                                  []concept
		Compose                                                                  struct {
			Include []struct {
				System  string
				Concept []concept
			}
		}
	}
	if json.Unmarshal(raw, &x) != nil {
		return nil // not a FHIR file, such as an index in another shape
	}
	title := cmp.Or(x.Title, x.Name)
	switch x.ResourceType {
	case "":
		if x.Name != "" && x.Version != "" && g.Name == "" {
			g.Name = x.Name + " " + x.Version
		}
	case "StructureDefinition":
		if x.Kind != "resource" || x.Derivation != "constraint" || x.URL == "" {
			return nil
		}
		p := profile{url: x.URL, kind: x.Type, title: title, parts: map[string]element{}}
		for _, e := range x.Snapshot.Element {
			id, el := part(e)
			if _, twice := p.parts[id]; id != "" && !twice {
				p.parts[id] = el
				p.order = append(p.order, id)
			}
		}
		if len(p.parts) == 0 {
			return fmt.Errorf("a profile for %s has no snapshot, so it cannot be compared", short(x.Type))
		}
		g.profiles[x.URL] = p
	case "CodeSystem", "ValueSet":
		if x.URL == "" {
			return nil
		}
		l := list{title: title, codes: map[string]bool{}, whole: x.Content == "complete"}
		var take func(string, []concept)
		take = func(system string, c []concept) {
			for _, y := range c {
				k := y.Code
				if system != "" {
					k += " (" + system + ")"
				}
				if !l.codes[k] && y.Code != "" {
					l.codes[k] = true
					l.order = append(l.order, k)
				}
				take(system, y.Concept)
			}
		}
		take("", x.Concept)
		for _, i := range x.Compose.Include {
			take(i.System, i.Concept)
		}
		g.codes[x.URL] = l
	}
	return nil
}

func short(s string) string { return s[:min(len(s), 60)] }

func part(raw []byte) (string, element) {
	var x struct {
		ID, Path, Max string
		Min           int
		MustSupport   bool
		Type          []struct {
			Code          string
			TargetProfile []string
		}
		Binding struct{ Strength, ValueSet string }
	}
	var any map[string]json.RawMessage
	if json.Unmarshal(raw, &x) != nil || json.Unmarshal(raw, &any) != nil {
		return "", element{}
	}
	e := element{Min: x.Min, Max: x.Max, Must: x.MustSupport}
	var types []string
	for _, t := range x.Type {
		types = append(types, strings.TrimPrefix(t.Code, "http://hl7.org/fhirpath/System."))
	}
	slices.Sort(types)
	e.Types = strings.Join(slices.Compact(types), " or ")
	if x.Binding.Strength == "required" || x.Binding.Strength == "extensible" { // weaker ones are advice
		e.Strength = x.Binding.Strength
		e.Binding, _, _ = strings.Cut(x.Binding.ValueSet, "|")
	}
	for k, v := range any {
		if strings.HasPrefix(k, "fixed") || strings.HasPrefix(k, "pattern") {
			var b bytes.Buffer
			_ = json.Compact(&b, v)
			e.Fixed = b.String()
		}
	}
	return cmp.Or(x.ID, x.Path), e
}

// Change is one difference.
type Change struct {
	Where string `json:"where"` // the profile or code list
	Part  string `json:"part"`
	What  string `json:"what"`
}

// Result is the whole comparison.
type Result struct {
	SchemaVersion int      `json:"schemaVersion"`
	Before        string   `json:"before"`
	After         string   `json:"after"`
	Changes       []Change `json:"changes"`
	Alone         []string `json:"alone"` // in one guide only, or impossible to pair
	Compared      int      `json:"compared"`
}

// Compare shows how after differs from before.
func Compare(before, after *Guide) Result {
	r := Result{SchemaVersion: 1, Before: cmp.Or(before.Name, "the first guide"), After: cmp.Or(after.Name, "the second guide"), Changes: []Change{}, Alone: []string{}}
	used := map[string]bool{}
	for _, url := range sorted(before.profiles) {
		a := before.profiles[url]
		b, ok := after.profiles[url]
		if !ok { // another guide: pair by the kind of record, when each has just one
			b, ok = only(after, a.kind)
			_, mine := only(before, a.kind)
			_, taken := before.profiles[b.url]
			ok = ok && mine && !taken
		}
		if !ok {
			r.Alone = append(r.Alone, fmt.Sprintf("%s (%s): only in %s", a.title, a.kind, r.Before))
			continue
		}
		used[b.url] = true
		r.Compared++
		r.profile(a, b)
	}
	for _, url := range sorted(after.profiles) {
		if b := after.profiles[url]; !used[url] {
			r.Alone = append(r.Alone, fmt.Sprintf("%s (%s): only in %s", b.title, b.kind, r.After))
		}
	}
	for _, url := range sorted(before.codes) {
		a := before.codes[url]
		b, ok := after.codes[url]
		if !ok {
			continue // guides name their lists differently, so a missing address proves nothing
		}
		r.Compared++
		for _, c := range a.order {
			if !b.codes[c] {
				r.Changes = append(r.Changes, Change{a.title, c, "code removed"})
			}
		}
		for _, c := range b.order {
			if !a.codes[c] {
				r.Changes = append(r.Changes, Change{a.title, c, "code added"})
			}
		}
	}
	return r
}

func sorted[T any](m map[string]T) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	slices.Sort(out)
	return out
}

func only(g *Guide, kind string) (p profile, ok bool) {
	for _, x := range g.profiles {
		if x.kind == kind {
			if ok {
				return profile{}, false
			}
			p, ok = x, true
		}
	}
	return p, ok
}

func (r *Result) profile(a, b profile) {
	say := func(part, what string) { r.Changes = append(r.Changes, Change{a.kind, part, what}) }
	for _, id := range a.order {
		x := a.parts[id]
		y, ok := b.parts[id]
		if !ok {
			// Slices and details are named freely, so only a demand that went away matters.
			if x.Min > 0 && a.reached(id) {
				say(id, "no longer asked for")
			}
			continue
		}
		if x.Max != "0" && y.Max == "0" {
			say(id, "now forbidden")
			continue
		}
		if x.Max == "0" && y.Max != "0" {
			say(id, "no longer forbidden")
		}
		switch {
		case x.Min == 0 && y.Min > 0:
			say(id, "now required")
		case x.Min > 0 && y.Min == 0:
			say(id, "no longer required")
		case x.Min != y.Min:
			say(id, fmt.Sprintf("needs at least %d, was %d", y.Min, x.Min))
		}
		if x.Max != y.Max && x.Max != "0" && y.Max != "0" {
			say(id, fmt.Sprintf("allows up to %s, was %s", y.Max, x.Max))
		}
		if !x.Must && y.Must {
			say(id, "now must be supported")
		} else if x.Must && !y.Must {
			say(id, "no longer must be supported")
		}
		if x.Types != y.Types && x.Types != "" && y.Types != "" {
			say(id, fmt.Sprintf("holds %s, was %s", y.Types, x.Types))
		}
		if x.Binding != y.Binding || x.Strength != y.Strength {
			say(id, fmt.Sprintf("codes come from %s, was %s", codes(y), codes(x)))
		}
		if x.Fixed != y.Fixed {
			say(id, "its set value changed")
		}
	}
	for _, id := range b.order {
		if _, ok := a.parts[id]; !ok && b.parts[id].Min > 0 && b.reached(id) {
			say(id, "newly asked for")
		}
	}
}

// reached reports whether every part above this one is required too, so the demand always holds.
func (p profile) reached(id string) bool {
	for {
		i := strings.LastIndex(id, ".")
		if i < 0 {
			return true
		}
		if id = id[:i]; strings.Contains(id, ".") && p.parts[id].Min == 0 {
			return false
		}
	}
}

func codes(e element) string {
	if e.Strength == "" {
		return "no set list"
	}
	return fmt.Sprintf("%s (%s)", cmp.Or(e.Binding, "an unnamed list"), e.Strength)
}

// Text writes the comparison for people. clean makes text from a guide safe to print.
func (r Result) Text(w io.Writer, clean func(string) string) {
	fmt.Fprintf(w, "Before: %s\nAfter:  %s\n%d profiles and code lists compared, %d differences.\n", clean(r.Before), clean(r.After), r.Compared, len(r.Changes))
	last := ""
	for _, c := range r.Changes {
		if c.Where != last {
			fmt.Fprintf(w, "\n%s\n", clean(c.Where))
			last = c.Where
		}
		fmt.Fprintf(w, "  %s: %s\n", clean(c.Part), clean(c.What))
	}
	if len(r.Alone) > 0 {
		fmt.Fprintln(w, "\nNot compared")
		for _, s := range r.Alone {
			fmt.Fprintf(w, "  %s\n", clean(s))
		}
	}
	fmt.Fprintln(w, "\nThis shows what the guides say, not which one is right.")
}
