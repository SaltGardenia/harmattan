// Package ready compares saved reports with what Nigeria asks of health software.
// It has no clock, disk or network. It never says a system is certified or lawful.
package ready

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"
)

// Source is one official text.
type Source struct {
	ID     string `json:"id"`
	Title  string `json:"title"`
	Owner  string `json:"owner"`
	Link   string `json:"link"`
	Status string `json:"status"` // one of Statuses
	Date   string `json:"date"`   // the month it was published or approved
	// From is the day it starts. When only others have said so, Reported names them.
	From         string `json:"from"`
	When         string `json:"when"` // words for From, when the exact day is not known
	Reported     string `json:"reported"`
	ReportedLink string `json:"reportedLink"`
	Note         string `json:"note"`
}

// Requirement is one thing Nigeria asks for, in our own words.
//
// With Rules, one record of Kinds is enough evidence, and any of those rules is a failure in any record.
// Without Rules, every kind in Kinds needs a record, and a refused record is a failure.
// Guides are national profiles. When set, only records that name one are evidence, and with no Kinds, only they can fail.
type Requirement struct {
	Code   string   `json:"code"`
	Title  string   `json:"title"`
	Source string   `json:"source"`
	Place  string   `json:"place"`
	How    string   `json:"how"`
	Kinds  []string `json:"kinds"`
	Guides []string `json:"guides"`
	Rules  []string `json:"rules"`
	Tests  []string `json:"tests"`
	Yours  bool     `json:"yours"` // only its maker can prove it
}

// List is the whole file.
type List struct {
	Read         string        `json:"read"` // the day the sources were last checked
	Sources      []Source      `json:"sources"`
	Requirements []Requirement `json:"requirements"`
}

// Statuses, the firmest first.
var Statuses = []string{"in_force", "approved", "draft", "plan", "bill"}

func (l List) source(id string) (Source, bool) {
	i := slices.IndexFunc(l.Sources, func(s Source) bool { return s.ID == id })
	if i < 0 {
		return Source{}, false
	}
	return l.Sources[i], true
}

// Load reads the list and refuses one that could mislead.
func Load(raw []byte) (List, error) {
	var l List
	d := json.NewDecoder(bytes.NewReader(raw))
	d.DisallowUnknownFields()
	if err := d.Decode(&l); err != nil {
		return l, fmt.Errorf("read the requirements: %w", err)
	}
	if !day(l.Read) || len(l.Requirements) == 0 {
		return l, errors.New("the requirements need the day they were read, and at least one entry")
	}
	seen := map[string]bool{}
	for _, s := range l.Sources {
		_, month := time.Parse("2006-01", s.Date)
		switch {
		case seen[s.ID]:
			return l, fmt.Errorf("source %s appears twice", s.ID)
		case s.ID == "" || s.Title == "" || s.Owner == "" || !web(s.Link) || month != nil:
			return l, fmt.Errorf("source %s needs a title, an owner, an https link and a month", s.ID)
		case !slices.Contains(Statuses, s.Status):
			return l, fmt.Errorf("source %s: use one of %s as its status", s.ID, strings.Join(Statuses, ", "))
		case s.From != "" && (!day(s.From) || s.Reported == "" || !web(s.ReportedLink)):
			return l, fmt.Errorf("source %s: a start date needs a day, who gave it and an https link", s.ID)
		}
		seen[s.ID] = true
	}
	for _, r := range l.Requirements {
		_, known := l.source(r.Source)
		ours := len(r.Kinds)+len(r.Guides)+len(r.Tests) > 0
		switch {
		case seen[r.Code]:
			return l, fmt.Errorf("%s appears twice", r.Code)
		case r.Code == "" || r.Title == "" || r.Place == "" || r.How == "" || !known:
			return l, fmt.Errorf("%s needs a title, a known source, a place in it and advice", r.Code)
		case ours == r.Yours:
			return l, fmt.Errorf("%s needs either something that shows it, or \"yours\"", r.Code)
		case len(r.Rules) > 0 && len(r.Kinds)+len(r.Guides) == 0:
			return l, fmt.Errorf("%s has rules but no records for them", r.Code)
		}
		seen[r.Code] = true
	}
	return l, nil
}

func day(s string) bool { _, err := time.Parse(time.DateOnly, s); return err == nil }

func web(s string) bool { return strings.HasPrefix(s, "https://") }
