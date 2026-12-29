package rules

import (
	"slices"
	"strings"
)

// Saved is the list of rules in use at one time.
type Saved struct {
	SchemaVersion int    `json:"schemaVersion"`
	Packs         string `json:"packs"`
	RulesID       string `json:"rulesId"`
	Rules         []Rule `json:"rules"`
}

// Difference is one rule that is not as it was.
type Difference struct{ What, Code, Detail string }

// Compare lists what was added, removed or changed, by code.
func Compare(before, now Saved) []Difference {
	old := map[string]Rule{}
	for _, r := range before.Rules {
		old[r.Code] = r
	}
	var out []Difference
	for _, r := range now.Rules {
		was, ok := old[r.Code]
		delete(old, r.Code)
		if !ok {
			out = append(out, Difference{"added", r.Code, string(r.Answer) + ": " + r.Title})
			continue
		}
		var what []string
		if was.Answer != r.Answer {
			what = append(what, "answer from "+string(was.Answer)+" to "+string(r.Answer))
		}
		for _, x := range [][3]string{{was.Title, r.Title, "title"}, {was.Why, r.Why, "reason"}, {was.Fix, r.Fix, "fix"}, {was.Source, r.Source, "source"}, {was.Date, r.Date, "date"}, {was.Review + was.ReviewedBy, r.Review + r.ReviewedBy, "review"}, {was.From, r.From, "pack"}} {
			if x[0] != x[1] {
				what = append(what, x[2])
			}
		}
		if len(what) > 0 {
			out = append(out, Difference{"changed", r.Code, strings.Join(what, ", ")})
		}
	}
	for code, r := range old {
		out = append(out, Difference{"removed", code, string(r.Answer) + ": " + r.Title})
	}
	slices.SortFunc(out, func(a, b Difference) int { return strings.Compare(a.Code, b.Code) })
	return out
}

// Save gives every rule in use, in the form Compare reads.
func Save(p *Pack, fhir Set) Saved {
	return Saved{SchemaVersion: 1, Packs: p.Title(), RulesID: p.ID(), Rules: append(slices.Clone(p.Rules), fhir.Rules...)}
}
