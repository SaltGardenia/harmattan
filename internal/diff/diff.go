// Package diff compares two saved reports. What it could not see twice, it never calls fixed.
package diff

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"slices"
	"strings"
)

// Line is one thing that changed.
type Line struct {
	What  string `json:"what"` // fixed, new, gone or unsure
	Where string `json:"where"`
	Code  string `json:"code"`
	Title string `json:"title"`
}

// Result is the whole comparison.
type Result struct {
	SchemaVersion int      `json:"schemaVersion"`
	Lines         []Line   `json:"lines"`
	Same          int      `json:"same"` // problems in both
	Notes         []string `json:"notes"`
}

// Worse reports whether anything new must be looked at.
func (r Result) Worse() bool {
	return slices.ContainsFunc(r.Lines, func(l Line) bool { return l.What == "new" || l.What == "unsure" })
}

// saved holds the parts of either kind of report that matter here.
type saved struct {
	SchemaVersion int
	Tool          string
	Pack          string
	RulesID       string
	Address       string
	Seed          uint32
	Results       []struct {
		Record   string
		Answer   string
		Findings []struct{ Code, Title, Answer string }
	}
	Tests []struct{ Code, Title, Result string }
}

func read(raw []byte) (saved, error) {
	var s saved
	if json.Unmarshal(raw, &s) != nil || s.SchemaVersion != 1 || !strings.HasPrefix(s.Tool, "harmattan ") || (s.Results == nil) == (s.Tests == nil) {
		return s, errors.New("that is not a report saved with --json")
	}
	return s, nil
}

type key struct{ where, code string }

// Compare reads two reports of the same kind.
func Compare(before, after []byte) (Result, error) {
	out := Result{SchemaVersion: 1, Lines: []Line{}, Notes: []string{}}
	a, err := read(before)
	if err != nil {
		return out, fmt.Errorf("the first file: %w", err)
	}
	b, err := read(after)
	if err != nil {
		return out, fmt.Errorf("the second file: %w", err)
	}
	if (a.Tests == nil) != (b.Tests == nil) {
		return out, errors.New("one report is about records and the other about a system")
	}
	if a.RulesID != b.RulesID || a.Pack != b.Pack {
		out.Notes = append(out.Notes, "The rules were not the same, so a change may come from the rules.")
	}
	if a.Tool != b.Tool {
		out.Notes = append(out.Notes, "The Harmattan versions were not the same.")
	}
	if a.Address != b.Address {
		out.Notes = append(out.Notes, "The two runs tested different systems.")
	}
	if a.Seed != b.Seed {
		out.Notes = append(out.Notes, "The seeds were not the same, so the invented patients differed.")
	}
	if a.Tests != nil {
		out.tests(a, b)
	} else {
		out.records(a, b)
	}
	order := []string{"new", "unsure", "gone", "fixed"}
	slices.SortStableFunc(out.Lines, func(x, y Line) int { return slices.Index(order, x.What) - slices.Index(order, y.What) })
	return out, nil
}

func (r *Result) add(what, where, code, title string) {
	r.Lines = append(r.Lines, Line{what, where, code, title})
}

func (r *Result) tests(a, b saved) {
	now := map[string]string{}
	for _, t := range b.Tests {
		now[t.Code] = t.Result
	}
	was := map[string]string{}
	for _, t := range a.Tests {
		was[t.Code] = t.Result
		if _, there := now[t.Code]; !there && t.Result != "pass" {
			r.add("gone", "", t.Code, t.Title)
		}
	}
	for _, t := range b.Tests {
		old, known := was[t.Code]
		switch {
		case t.Result == "fail" && old == "fail":
			r.Same++
		case t.Result == "fail":
			r.add("new", "", t.Code, t.Title)
		case t.Result == "pass" && known && old != "pass":
			r.add("fixed", "", t.Code, t.Title)
		case t.Result != "pass" && old != t.Result:
			r.add("unsure", "", t.Code, t.Title)
		case t.Result != "pass":
			r.Same++
		}
	}
}

func (r *Result) records(a, b saved) {
	count := func(s saved) (found map[key]int, title map[string]string, order []key, answer map[string]string) {
		found, title, answer = map[key]int{}, map[string]string{}, map[string]string{}
		for _, x := range s.Results {
			if answer[x.Record] != "not_checked" { // two records under one name: remember the doubt
				answer[x.Record] = x.Answer
			}
			for _, f := range x.Findings {
				k := key{x.Record, f.Code}
				if found[k]++; found[k] == 1 {
					order = append(order, k)
				}
				title[f.Code] = f.Title
			}
		}
		return
	}
	was, oldTitle, oldOrder, _ := count(a)
	now, title, order, answer := count(b)
	unseen := map[key]bool{} // "could not check" findings are doubts, not faults
	for _, x := range b.Results {
		for _, f := range x.Findings {
			unseen[key{x.Record, f.Code}] = f.Answer == "not_checked"
		}
	}
	for _, k := range order {
		same := min(was[k], now[k])
		r.Same += same
		what := "new"
		if unseen[k] {
			what = "unsure"
		}
		for range now[k] - same {
			r.add(what, k.where, k.code, title[k.code])
		}
	}
	for _, k := range oldOrder {
		what := "fixed"
		if a, there := answer[k.where]; !there {
			what = "gone"
		} else if a == "not_checked" {
			what = "unsure"
		}
		for range was[k] - min(was[k], now[k]) {
			r.add(what, k.where, k.code, oldTitle[k.code])
		}
	}
}

// Words say what each kind of change means.
var words = map[string]string{"new": "New", "unsure": "Could not tell", "gone": "Not in the second run", "fixed": "Fixed"}

// Text writes the comparison for people. clean makes text from a file safe to print.
func (r Result) Text(w io.Writer, clean func(string) string) {
	n := map[string]int{}
	for _, l := range r.Lines {
		n[l.What]++
	}
	fmt.Fprintf(w, "%d fixed, %d new, %d the same.", n["fixed"], n["new"], r.Same)
	for _, k := range slices.Sorted(maps.Keys(n)) {
		if k == "gone" || k == "unsure" {
			fmt.Fprintf(w, " %s: %d.", words[k], n[k])
		}
	}
	fmt.Fprintln(w)
	last := ""
	for _, l := range r.Lines {
		if l.What != last {
			fmt.Fprintf(w, "\n%s\n", words[l.What])
			last = l.What
		}
		where := ""
		if l.Where != "" {
			where = clean(l.Where) + ": "
		}
		fmt.Fprintf(w, "  %s%s (%s)\n", where, clean(l.Title), clean(l.Code))
	}
	for _, s := range r.Notes {
		fmt.Fprintf(w, "\n%s", s)
	}
	if len(r.Notes) > 0 {
		fmt.Fprintln(w)
	}
}
