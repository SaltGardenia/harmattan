package rules

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
)

const (
	snomed = "http://snomed.info/sct"
	loinc  = "http://loinc.org"
	icd10  = "http://hl7.org/fhir/sid/icd-10"
	icd11  = "http://id.who.int/icd/release/11/" // each yearly edition has its own ending
)

var loincForm = regexp.MustCompile(`^[0-9]{1,7}-[0-9]$`)

// loincOdd are the 14 numbers LOINC gave a wrong last digit. All are retired, but old records hold them.
// LOINC confirmed them at https://forum.loinc.org/t/loinc-code-and-mod-10-check-digit-mismatch/1302
var loincOdd = []string{"11491-6", "11501-6", "5895-7", "5896-5", "5897-3", "5928-1", "6028-3", "6415-5", "6580-7", "6645-7", "6646-5", "6647-3", "6648-1", "6649-9"}

// loincOK checks the form and the last digit, by LOINC's own sum. It can't say whether the number was ever given out.
func loincOK(s string) bool {
	if slices.Contains(loincOdd, s) {
		return true
	}
	if !loincForm.MatchString(s) {
		return false
	}
	digits, sum := s[:len(s)-2], 0
	for i := range len(digits) {
		d := int(digits[len(digits)-1-i] - '0')
		if i%2 == 0 {
			if d *= 2; d > 9 {
				d -= 9
			}
		}
		sum += d
	}
	return (sum+int(s[len(s)-1]-'0'))%10 == 0
}

// inList reports whether a coded part holds a code from one of these lists.
func inList(concept any, lists ...string) bool {
	c, _ := concept.(map[string]any)
	return slices.ContainsFunc(objects(c, "coding"), func(x map[string]any) bool {
		system := text(x, "system")
		return strings.TrimSpace(text(x, "code")) != "" && slices.ContainsFunc(lists, func(l string) bool {
			return system == l || (l == icd11 && strings.HasPrefix(system, l))
		})
	})
}

func (r *run) diagnosis(i int, d map[string]any) {
	status, _ := d["verificationStatus"].(map[string]any)
	if slices.ContainsFunc(objects(status, "coding"), func(x map[string]any) bool { return text(x, "code") == "entered-in-error" }) {
		return
	}
	if !inList(d["code"], snomed, icd11) {
		detail := ""
		if inList(d["code"], icd10) {
			detail = "It uses ICD-10, which the national plan does not name for diagnoses."
		}
		r.add(i, "NG-DIAG-001", "code", detail)
	}
}

func (r *run) observed(i int, d map[string]any) {
	if mistaken(d) {
		return
	}
	lab := slices.ContainsFunc(objects(d, "category"), func(c map[string]any) bool {
		return slices.ContainsFunc(objects(c, "coding"), func(x map[string]any) bool { return text(x, "code") == "laboratory" })
	})
	if lab && !inList(d["code"], loinc, snomed) {
		r.add(i, "NG-LAB-001", "code", "")
	}
	r.loincs(i, d["code"], "code", "code")
	for n, c := range objects(d, "component") {
		r.loincs(i, c["code"], "component.code", fmt.Sprintf("component[%d].code", n))
	}
}

func (r *run) report(i int, d map[string]any) {
	if !mistaken(d) {
		r.loincs(i, d["code"], "code", "code")
	}
}

// loincs checks each LOINC number in one coded part.
func (r *run) loincs(i int, concept any, where, at string) {
	c, _ := concept.(map[string]any)
	for n, x := range objects(c, "coding") {
		if text(x, "system") == loinc && !loincOK(text(x, "code")) {
			r.addAt(i, "NG-LAB-002", where, fmt.Sprintf("%s.coding[%d].code", at, n), "")
		}
	}
}
