package rules

import (
	"encoding/json"
	"math/big"
	"slices"
	"strconv"
	"strings"
)

// Kinds are the record kinds that have rules.
var Kinds = []string{"Patient", "Immunization", "Medication", "MedicationRequest", "MedicationDispense", "Coverage", "Claim"}

// Covers reports whether a record kind has rules.
func Covers(kind string) bool { return slices.Contains(Kinds, kind) }

// addresses lists every record by the links that may lead to it.
func addresses(records []Record) map[string]int {
	out := map[string]int{}
	put := func(at string, i int) {
		if old, taken := out[at]; taken && old != i {
			i = -1 // two records answer to this link, so it leads nowhere certain
		}
		out[at] = i
	}
	for i, rec := range records {
		if rec.Parent != "" {
			continue // found through the record that holds it
		}
		if id := text(rec.Data, "id"); id != "" {
			put(text(rec.Data, "resourceType")+"/"+id, i)
		}
		if rec.URL != "" {
			put(rec.URL, i)
		}
	}
	return out
}

// target is a record that a link led to. Key is the same for two links only when they lead to one record.
type target struct {
	key  string
	data map[string]any
}

// follow finds the one record of this kind that a link leads to. It gives false when unsure.
func (r *run) follow(from int, link any, kind string) (target, bool) {
	m, _ := link.(map[string]any)
	ref := text(m, "reference")
	if inside, ok := strings.CutPrefix(ref, "#"); ok {
		var found []map[string]any
		for _, c := range objects(r.recs[from].Data, "contained") {
			if inside != "" && text(c, "id") == inside {
				found = append(found, c)
			}
		}
		if len(found) != 1 || text(found[0], "resourceType") != kind {
			return target{}, false
		}
		return target{strconv.Itoa(from) + ref, found[0]}, true
	}
	i, ok := r.links[ref]
	if ref == "" || !ok || i < 0 || r.res[i].Kind != kind {
		return target{}, false
	}
	return target{strconv.Itoa(i), r.recs[i].Data}, true
}

// differ reports whether two links surely lead to two different patients.
func (r *run) differ(from int, a any, fromB int, b any) bool {
	x, okX := r.follow(from, a, "Patient")
	y, okY := r.follow(fromB, b, "Patient")
	return okX && okY && x.key != y.key
}

func mistaken(d map[string]any) bool { return text(d, "status") == "entered-in-error" }

// number reads an exact number. It gives nil when there is none, or when it is too long to be real.
func number(v any) *big.Rat {
	s := ""
	switch n := v.(type) {
	case json.Number:
		s = n.String()
	case float64:
		b, _ := json.Marshal(n)
		s = string(b)
	case int:
		return big.NewRat(int64(n), 1)
	}
	if s == "" || len(s) > 30 || strings.ContainsAny(s, "eE") {
		return nil // an exponent could ask for a number that fills the memory
	}
	out, ok := new(big.Rat).SetString(s)
	if !ok {
		return nil
	}
	return out
}
