package standard

import (
	"crypto/sha1" // #nosec G505 -- the FHIR standard fixes SHA-1 for attachment hashes; nothing here relies on it for safety
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/url"
	"strings"
)

// extra covers what the library lets through although the official HL7 checker does not.
// Each part exists because an official case, or a silent pass, showed the gap.
type extra struct {
	knows func(system string) bool // whether the whole code list is here
	safe  func(path string) (shown, hidden string)
	found []Issue
	moved map[string]string // the part that names a renamed list, and the list's new address
}

// outside names the big public code lists that are too large, or not free, to ship here.
var outside = map[string]string{
	"http://snomed.info/sct": "SNOMED CT is not included", "http://loinc.org": "LOINC is not included",
	"http://hl7.org/fhir/sid/cvx": "CVX is not included", "http://hl7.org/fhir/sid/icd-10": "ICD-10 is not included",
	"http://www.whocc.no/atc": "ATC is not included", "http://id.who.int/icd/release/11/mms": "ICD-11 is not included",
	"http://www.cms.gov/Medicare/Coding/ICD10": "ICD-10-PCS is not included",
}

// moved gives the new address of a code list that a national guide renamed. Both sides are ours, never a record's.
var moved = map[string]string{
	"https://fhir-ig.digitalhealth.gov.ng/CodeSystem/ng-vaccine-local": "https://fhir-ig.digitalhealth.gov.ng/CodeSystem/ng-vaccine-local-cs",
}

const longest = 1 << 20 // the standard's limit for text, in bytes

func (x *extra) add(code, path, detail string) {
	shown, hidden := x.safe(path)
	x.found = append(x.found, Issue{Code: code, Path: shown, Hidden: hidden, Detail: detail})
}

func (x *extra) object(path string, m map[string]any) {
	if kind, ok := m["resourceType"].(string); ok {
		if !strings.Contains(path, ".") {
			path = kind
		}
		if shadow, _ := m["_id"].(map[string]any); shadow["extension"] != nil {
			x.add("FHIR-008", path+".id", "")
		}
		if kind == "Bundle" {
			x.bundle(path, m)
		}
	}
	x.attachment(path, m)
	for key, v := range m {
		at := path + "." + key
		if strings.HasPrefix(key, "_") {
			if list, ok := v.([]any); ok {
				values, _ := m[key[1:]].([]any)
				x.gaps(path+"."+key[1:], values, list)
			}
		} else if list, ok := v.([]any); ok {
			shadow, _ := m["_"+key].([]any)
			x.gaps(at, list, shadow)
		}
		if key != "data" {
			x.value(key, at, v)
		}
	}
}

func (x *extra) value(key, path string, v any) {
	switch v := v.(type) {
	case string:
		if len(v) > longest {
			x.add("FHIR-004", path, "over 1 MB of text")
		}
	case []any:
		for i, item := range v {
			x.value(key, fmt.Sprintf("%s[%d]", path, i), item)
		}
	case map[string]any:
		if key == "coding" || strings.HasSuffix(key, "Coding") {
			system, _ := v["system"].(string)
			if to := moved[system]; to != "" {
				shown, _ := x.safe(path)
				x.moved[shown] = to
			}
			if code, _ := v["code"].(string); code != "" && system != "" && !x.knows(system) {
				x.add("FHIR-012", path, outside[system])
			}
		}
		x.object(path, v)
	}
}

// gaps finds places in a list that hold neither a value nor an explanation of its absence.
func (x *extra) gaps(path string, values, notes []any) {
	for i := range max(len(values), len(notes)) {
		if (i >= len(values) || values[i] == nil) && (i >= len(notes) || notes[i] == nil) {
			x.add("FHIR-001", fmt.Sprintf("%s[%d]", path, i), "an empty place in a list")
		}
	}
}

func (x *extra) bundle(path string, m map[string]any) {
	if m["signature"] != nil {
		x.add("FHIR-010", path+".signature", "signatures are not verified")
	}
	once := map[string]bool{}
	links, _ := m["link"].([]any)
	for i, l := range links {
		link, _ := l.(map[string]any)
		if rel, _ := link["relation"].(string); rel != "" {
			if once[rel] {
				x.add("FHIR-003", fmt.Sprintf("%s.link[%d].relation", path, i), "")
			}
			once[rel] = true
		}
	}
	entries, _ := m["entry"].([]any)
	for i, e := range entries {
		entry, _ := e.(map[string]any)
		if full, ok := entry["fullUrl"].(string); ok {
			if u, err := url.Parse(full); err != nil || !u.IsAbs() {
				x.add("FHIR-007", fmt.Sprintf("%s.entry[%d].fullUrl", path, i), "not a full address")
			}
		}
	}
}

func (x *extra) attachment(path string, m map[string]any) {
	text, ok := m["data"].(string)
	if !ok || (m["contentType"] == nil && m["size"] == nil && m["hash"] == nil) {
		return
	}
	if kind, _ := m["contentType"].(string); kind != "" && !strings.Contains(kind, "/") {
		x.add("FHIR-005", path+".contentType", "")
	}
	data, err := base64.StdEncoding.DecodeString(strings.NewReplacer(" ", "", "\t", "", "\r", "", "\n", "").Replace(text))
	if err != nil {
		x.add("FHIR-004", path+".data", "")
		return
	}
	if size, ok := m["size"].(json.Number); ok && size.String() != fmt.Sprint(len(data)) {
		x.add("FHIR-004", path+".size", "does not match the file")
	}
	if hash, ok := m["hash"].(string); ok {
		sum := sha1.Sum(data) // #nosec G401 -- see the import
		if hash != base64.StdEncoding.EncodeToString(sum[:]) {
			x.add("FHIR-004", path+".hash", "does not match the file")
		}
	}
}

// renamed explains a refused code when only its list's address is out of date.
func (x *extra) renamed(found []Issue) {
	for i, is := range found {
		for path, to := range x.moved {
			if is.Code == "FHIR-005" && (is.Path == path || strings.HasPrefix(path, is.Path+".") || strings.HasPrefix(is.Path, path+".")) {
				found[i].Detail = "Nigeria renamed this code list. Its new address is " + to
			}
		}
	}
}
