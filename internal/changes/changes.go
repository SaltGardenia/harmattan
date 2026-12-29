// Package changes reads CHANGELOG.md, the one place that says what changed. The website's page, the notes on a
// GitHub release and the version everywhere else all come from it.
package changes

import (
	"cmp"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// Release is one version and what changed in it. Date is empty until it is out.
type Release struct {
	Version, Date, About string
	Groups               []Group
	Text                 string // the same, as it was written
}

// Group is one kind of change, such as Added or Fixed.
type Group struct {
	Name string
	News []string
}

// When says the date in words.
func (r Release) When() string {
	d, err := time.Parse(time.DateOnly, r.Date)
	if err != nil {
		return "Not released yet"
	}
	return d.Format("2 January 2006")
}

const unreleased = "## Unreleased"

var (
	number  = regexp.MustCompile(`^\d+\.\d+\.\d+$`)
	heading = regexp.MustCompile(`^## (\d+\.\d+\.\d+)(?: - (\d{4}-\d\d-\d\d|Unreleased))?$`)
	local   = regexp.MustCompile(`\]\((?:[^h]|h[^t])`)
)

// Parse reads every release, newest first. Work that has no version yet is left out.
func Parse(text string) ([]Release, error) {
	_, body, _ := strings.Cut("\n"+strings.ReplaceAll(text, "\r\n", "\n"), "\n## ")
	var all []Release
	for _, part := range strings.Split(body, "\n## ") {
		first, rest, _ := strings.Cut("## "+part, "\n")
		if first == unreleased {
			continue
		}
		m := heading.FindStringSubmatch(first)
		if m == nil {
			return nil, fmt.Errorf("the changelog has the heading %q. Write it like ## 1.2.0 - 2027-01-31", first)
		}
		r := Release{Version: m[1], Text: strings.TrimSpace(rest)}
		if m[2] != "" && m[2] != "Unreleased" {
			if _, err := time.Parse(time.DateOnly, m[2]); err != nil {
				return nil, fmt.Errorf("%s has a date that doesn't exist", r.Version)
			}
			r.Date = m[2]
		}
		if local.MatchString(rest) {
			return nil, fmt.Errorf("%s has a link that starts without https. It would break on the website or on GitHub", r.Version)
		}
		for l := range strings.SplitSeq(rest, "\n") {
			switch name, isGroup := strings.CutPrefix(l, "### "); {
			case strings.TrimSpace(l) == "":
			case isGroup:
				r.Groups = append(r.Groups, Group{Name: name})
			case strings.HasPrefix(l, "- ") && len(r.Groups) > 0:
				g := &r.Groups[len(r.Groups)-1]
				g.News = append(g.News, l[2:])
			case len(r.Groups) == 0 && r.About == "":
				r.About = l
			default:
				return nil, fmt.Errorf("%s has a line that is not in a list: %q", r.Version, l)
			}
		}
		if len(r.Groups) == 0 {
			return nil, fmt.Errorf("%s says nothing about what changed", r.Version)
		}
		if n := len(all); n > 0 && !newer(all[n-1].Version, r.Version) {
			return nil, fmt.Errorf("%s should come before %s", r.Version, all[n-1].Version)
		}
		all = append(all, r)
	}
	if len(all) == 0 {
		return nil, fmt.Errorf("the changelog has no release")
	}
	return all, nil
}

// Start gives the unreleased changes a version and a date, and leaves an empty place for the next ones.
func Start(text, version, date string) (string, error) {
	if !number.MatchString(version) {
		return "", fmt.Errorf("write the version as three numbers, such as 1.2.0")
	}
	title, planned := "## "+version+" - "+date, "## "+version+" - Unreleased"
	if strings.Contains(text, planned+"\n") {
		text = strings.Replace(strings.Replace(text, unreleased+"\n\n", "", 1), planned, unreleased+"\n\n"+title, 1)
	} else {
		if all, err := Parse(text); err != nil {
			return "", err
		} else if !newer(version, all[0].Version) {
			return "", fmt.Errorf("%s is not newer than %s", version, all[0].Version)
		}
		text = strings.Replace(text, unreleased, unreleased+"\n\n"+title, 1)
	}
	if _, err := Parse(text); err != nil {
		return "", err
	}
	if !strings.Contains(text, title+"\n") {
		return "", fmt.Errorf("the changelog has no %q part", unreleased)
	}
	return text, nil
}

func newer(a, b string) bool {
	x, y := strings.Split(a, "."), strings.Split(b, ".")
	for i := range x {
		p, _ := strconv.Atoi(x[i])
		q, _ := strconv.Atoi(y[i])
		if c := cmp.Compare(p, q); c != 0 {
			return c > 0
		}
	}
	return false
}
