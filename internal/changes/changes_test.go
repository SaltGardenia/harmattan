package changes

import (
	"os"
	"reflect"
	"strings"
	"testing"
)

const sample = `# Changelog

Words about versions.

## Unreleased

## 1.1.0 - 2027-02-03

One line about it.

### Added
- A rule, NG-A-001.
- Another ` + "`command`" + `.

### Fixed
- A crash.

## 1.0.0 - Unreleased

### Checks
- Records.
`

func TestParse(t *testing.T) {
	got, err := Parse(sample)
	if err != nil {
		t.Fatal(err)
	}
	want := []Release{
		{Version: "1.1.0", Date: "2027-02-03", About: "One line about it.", Groups: []Group{{"Added", []string{"A rule, NG-A-001.", "Another `command`."}}, {"Fixed", []string{"A crash."}}},
			Text: "One line about it.\n\n### Added\n- A rule, NG-A-001.\n- Another `command`.\n\n### Fixed\n- A crash."},
		{Version: "1.0.0", Groups: []Group{{"Checks", []string{"Records."}}}, Text: "### Checks\n- Records."},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got  %+v\nwant %+v", got, want)
	}
	if got[0].When() != "3 February 2027" || got[1].When() != "Not released yet" {
		t.Error(got[0].When(), got[1].When())
	}
	for name, bad := range map[string]string{
		"no releases": "# Changelog\n", "an odd heading": "## Version two\n### Added\n- a\n", "a false date": "## 1.0.0 - 2027-02-30\n### Added\n- a\n",
		"nothing in it": "## 1.0.0 - 2027-02-03\n", "the same version twice": "## 1.0.0\n### Added\n- a\n## 1.0.0\n### Added\n- a\n",
		"an older version on top":             "## 1.0.0 - 2027-02-03\n### Added\n- a\n## 1.2.0 - 2027-02-03\n### Added\n- a\n",
		"a link that only works in one place": "## 1.0.0\n### Added\n- [a](docs/a.md)\n", "a line outside a list": "## 1.0.0\n### Added\nwords\n",
	} {
		if r, err := Parse(bad); err == nil {
			t.Errorf("%s was read as %+v", name, r)
		}
	}
}

func TestStart(t *testing.T) {
	next := strings.Replace(sample, "## Unreleased\n", "## Unreleased\n\n### Added\n- New.\n", 1)
	got, err := Start(next, "1.2.0", "2027-03-01")
	if err != nil || !strings.Contains(got, "## Unreleased\n\n## 1.2.0 - 2027-03-01\n\n### Added\n- New.\n") {
		t.Errorf("%v\n%s", err, got)
	}
	first := "# Changelog\n\n## 1.0.0 - Unreleased\n\n### Added\n- All.\n"
	if got, err = Start(first, "1.0.0", "2027-01-05"); err != nil || got != "# Changelog\n\n## Unreleased\n\n## 1.0.0 - 2027-01-05\n\n### Added\n- All.\n" {
		t.Errorf("%v\n%s", err, got)
	}
	for name, c := range map[string][2]string{"nothing new": {sample, "1.2.0"}, "older": {next, "1.0.1"}, "already out": {next, "1.1.0"}, "not a version": {next, "v1.2"}} {
		if _, err := Start(c[0], c[1], "2027-03-01"); err == nil {
			t.Errorf("%s was allowed", name)
		}
	}
}

func TestOurs(t *testing.T) {
	b, err := os.ReadFile("../../CHANGELOG.md")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Parse(string(b)); err != nil {
		t.Error(err)
	}
}
