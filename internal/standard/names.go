package standard

import (
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/gofhir/validator/v2/pkg/registry"
)

// names holds every word the standard and our guides use for a kind of record, a field or a slice.
// A sender can write anything where a name goes, even a person's, so any other word stays out of our answers.
type names struct{ kinds, fields, slices map[string]bool }

func readNames(r *registry.Registry) names {
	n := names{map[string]bool{}, map[string]bool{}, map[string]bool{}}
	var types []string
	for _, t := range r.AllTypes() {
		types = append(types, t)
		if r.IsResourceType(t) {
			n.kinds[t] = true
		}
	}
	add := func(e registry.ElementDefinition) {
		if e.SliceName != nil {
			n.slices[*e.SliceName] = true
		}
		field := e.Path[strings.LastIndex(e.Path, ".")+1:]
		stem, choice := strings.CutSuffix(field, "[x]")
		n.fields[stem] = true
		if choice { // value[x] is written valueString, valueCode and so on
			for _, t := range types {
				first, size := utf8.DecodeRuneInString(t)
				n.fields[stem+string(unicode.ToUpper(first))+t[size:]] = true
			}
		}
	}
	for _, u := range r.AllURLs() {
		sd := r.GetByURL(u)
		if sd == nil {
			continue
		}
		if sd.Snapshot != nil {
			for _, e := range sd.Snapshot.Element {
				add(e)
			}
		}
		if sd.Differential != nil {
			for _, e := range sd.Differential.Element {
				add(e)
			}
		}
	}
	return n
}

var step = regexp.MustCompile(`^_?([A-Za-z][A-Za-z0-9]*)(:[^\[\]]+)?(\[[0-9]{1,7}\])*$`)

// safe keeps the leading steps of a path that are the standard's own words. When it leaves any out,
// hidden is the whole path, for finding the line and never for showing.
func (n names) safe(path string) (shown, hidden string) {
	steps := strings.Split(path, ".")
	for i, s := range steps {
		m := step.FindStringSubmatch(s)
		if m == nil || !(n.fields[m[1]] || i == 0 && n.kinds[m[1]]) || (m[2] != "" && !n.slices[m[2][1:]]) {
			return strings.Join(steps[:i], "."), path
		}
	}
	return path, ""
}
