package rules

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"fmt"
	"io"
	"slices"
	"strings"
	"time"
	"unicode"
)

// Letters with marks used in Nigerian languages, and the plain letters people type instead.
var plain = func() map[rune]rune {
	m := map[rune]rune{}
	for to, from := range map[rune]string{
		'a': "áàâãäāǎạ", 'e': "éèêëēěẹẽếề", 'i': "íìîïīǐịĩ", 'o': "óòôõöōǒọốồ", 'u': "úùûüūǔụũ",
		'n': "ńǹñṅňṇ", 'm': "ḿṁ", 's': "ṣśš", 'g': "ḡǵ", 'b': "ɓ", 'd': "ɗḍ", 'k': "ƙ", 'y': "ƴýÿ", 'h': "ḥ", 'z': "ẓ",
	} {
		for _, r := range from {
			m[r] = to
		}
	}
	return m
}()

// fold keeps only plain letters and digits, so capitals, accents, spaces and hyphens make no difference.
func fold(s string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(s) {
		if p, ok := plain[r]; ok {
			r = p
		}
		if unicode.IsLetter(r) || r >= '0' && r <= '9' {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// steps counts the letters to add, drop or change to turn a into b. It stops counting past most.
func steps(a, b string, most int) int {
	x, y := []rune(a), []rune(b)
	if d := len(x) - len(y); d > most || -d > most {
		return most + 1
	}
	row := make([]int, len(y)+1)
	for j := range row {
		row[j] = j
	}
	for i, p := range x {
		last, best := row[0], i+1
		row[0] = i + 1
		for j, q := range y {
			c := last
			if p != q {
				c = 1 + min(last, row[j], row[j+1])
			}
			last, row[j+1] = row[j+1], c
			best = min(best, c)
		}
		if best > most {
			return most + 1
		}
	}
	return row[len(y)]
}

// Wards.

// wardURLs are where the two national guides put a ward.
var wardURLs = []string{"https://nphcda.gov.ng/ig/StructureDefinition/nigeria-administrative-ward", "https://fhir-ig.digitalhealth.gov.ng/StructureDefinition/ng-administrative-ward"}

type wards struct {
	in    map[string]map[string]bool // area code, then ward name
	areas map[string][]string        // ward name, then every area that has one
}

func wardKey(s string) string {
	words := strings.Fields(strings.ToLower(s))
	words = slices.DeleteFunc(words, func(w string) bool { w = strings.Trim(w, ".,()"); return w == "ward" || w == "wards" })
	return fold(strings.Join(words, " "))
}

func (p *Pack) readWards(gz []byte) error {
	z, err := gzip.NewReader(bytes.NewReader(gz))
	if err != nil {
		return fmt.Errorf("read ward names: %w", err)
	}
	var file struct {
		Wards map[string][]string `json:"wards"`
	}
	if err := json.NewDecoder(io.LimitReader(z, 4<<20)).Decode(&file); err != nil {
		return fmt.Errorf("read ward names: %w", err)
	}
	p.wards = wards{map[string]map[string]bool{}, map[string][]string{}}
	for code, names := range file.Wards {
		if _, ok := p.lgas[code]; !ok {
			return fmt.Errorf("the ward names use area %s, which is not on the national list", code)
		}
		p.wards.in[code] = map[string]bool{}
		for _, n := range names {
			k := wardKey(n)
			if k == "" || p.wards.in[code][k] {
				continue
			}
			p.wards.in[code][k] = true
			p.wards.areas[k] = append(p.wards.areas[k], code)
		}
	}
	if len(p.wards.in) != len(p.lgas) {
		return fmt.Errorf("ward names cover %d of %d areas", len(p.wards.in), len(p.lgas))
	}
	return nil
}

// elsewhere gives the area a ward name belongs to when it is surely not the one written.
// No ward list is official and complete, so an unknown name says nothing.
func (p *Pack) elsewhere(ward, lga string) (string, bool) {
	k := wardKey(ward)
	here := p.wards.in[lga]
	if k == "" || len(k) > 80 || here == nil || here[k] || k == fold(p.lgas[lga].Name) {
		return "", false
	}
	for _, part := range strings.FieldsFunc(ward, func(r rune) bool { return strings.ContainsRune("/(),", r) }) {
		if here[wardKey(part)] {
			return "", false
		}
	}
	// A name close to one that is here is most likely a spelling of it.
	most := 2
	if len(k) < 6 {
		most = 1
	}
	for n := range here {
		if strings.Contains(n, k) || strings.Contains(k, n) || steps(n, k, most) <= most {
			return "", false
		}
	}
	all := p.wards.areas[k]
	near := slices.DeleteFunc(slices.Clone(all), func(c string) bool { return p.lgas[c].State != p.lgas[lga].State })
	switch {
	case len(near) == 1:
		return near[0], true
	case len(near) > 1:
		return "", true
	case len(all) == 1:
		return all[0], true
	}
	return "", false // the name is unknown, or too common to say
}

func (r *run) ward(i int, at string, address map[string]any) {
	lga := strings.ToLower(text(address, "district"))
	a, ok := r.pack.lgas[lga]
	if s := text(address, "state"); !ok || s != "" && strings.ToUpper(s) != a.State {
		return // the area itself is in doubt, and another rule says so
	}
	for n, x := range objects(address, "extension") {
		if !slices.Contains(wardURLs, text(x, "url")) {
			continue
		}
		concept, _ := x["valueCodeableConcept"].(map[string]any)
		names := []string{text(concept, "text")}
		for _, c := range objects(concept, "coding") {
			names = append(names, text(c, "display"))
		}
		for _, name := range names {
			other, wrong := r.pack.elsewhere(name, lga)
			if !wrong {
				continue
			}
			// Area names come from the national list, never from the record.
			detail := "This ward name is listed in other areas of " + r.pack.states[a.State] + ", not in " + a.Name + "."
			if b, ok := r.pack.lgas[other]; ok {
				detail = "This ward name is listed in " + b.Name + ", " + r.pack.states[b.State] + ", not in " + a.Name + "."
			}
			r.addAt(i, "NG-PLACE-004", at, fmt.Sprintf("%s.extension[%d]", at, n), detail)
			break
		}
	}
}

// People who may be the same.

// person is what the search for repeated patients needs from one record.
type person struct {
	record             int
	id, born, sex      string
	nins, phones, name []string
	order              string // place among twins, if written
}

// Words written while a baby or patient has no name yet. Two of them say nothing about each other.
var placeholders = map[string]bool{"baby": true, "babyof": true, "infant": true, "newborn": true, "twin": true, "boy": true, "girl": true, "child": true, "unknown": true, "unnamed": true, "nil": true, "none": true}

// nameWords gives the first full name on a patient, in any order, without initials.
func nameWords(d map[string]any) []string {
	for _, n := range objects(d, "name") {
		all := strings.Fields(text(n, "family"))
		gs, _ := n["given"].([]any)
		for _, g := range gs {
			s, _ := g.(string)
			all = append(all, strings.Fields(s)...)
		}
		if len(all) == 0 {
			all = strings.Fields(text(n, "text"))
		}
		var out []string
		for _, w := range all {
			w = fold(w)
			if placeholders[w] {
				return nil
			}
			if len([]rune(w)) > 1 && len(w) <= 60 {
				out = append(out, w)
			}
		}
		if len(out) > 1 {
			return out[:min(len(out), 6)]
		}
	}
	return nil
}

// single turns doubled letters into one: Hassan and Hasan.
func single(w string) string { return string(slices.Compact([]rune(w))) }

// sound is the first letter and the consonants after it. Short names must match exactly instead.
func sound(w string) string {
	s := single(w)
	if len(s) < 5 {
		return "=" + s
	}
	first := []rune(s)[0]
	return string(first) + strings.Map(func(r rune) rune {
		if strings.ContainsRune("aeiouhy", r) {
			return -1
		}
		return r
	}, s[len(string(first)):])
}

// alike says whether two words may be one name in two spellings.
func alike(a, b string) bool {
	if a == b {
		return true
	}
	a, b = single(a), single(b)
	// Hassan and Hussaini, or Hassana and Hussaina, are usual names for a pair of twins.
	if strings.HasPrefix(a, "has") && strings.HasPrefix(b, "hus") || strings.HasPrefix(a, "hus") && strings.HasPrefix(b, "has") {
		return false
	}
	return sound(a) == sound(b) && len([]rune(sound(a))) > 1 && steps(a, b, 2) <= 2
}

// sameName says whether every name matches one on the other record, in any order.
// One record may carry one name more, as when a middle name is left out.
func sameName(a, b []string) bool {
	if len(a) > len(b) {
		a, b = b, a
	}
	if len(a) < 2 || len(b)-len(a) > 1 {
		return false
	}
	used := make([]bool, len(b))
	var fit func(i int) bool
	fit = func(i int) bool {
		if i == len(a) {
			return true
		}
		for j := range b {
			if !used[j] && alike(a[i], b[j]) {
				used[j] = true
				if fit(i + 1) {
					return true
				}
				used[j] = false
			}
		}
		return false
	}
	return fit(0)
}

func share(a, b []string) bool {
	return slices.ContainsFunc(a, func(x string) bool { return slices.Contains(b, x) })
}

// maybeSame says whether two records may be one person. When anything says otherwise, they are two.
func maybeSame(a, b person) bool {
	switch {
	case a.id != "" && a.id == b.id: // the same record read twice
	case a.born != b.born:
	case (a.sex == "male" || a.sex == "female") && (b.sex == "male" || b.sex == "female") && a.sex != b.sex:
	case a.order != "" && b.order != "" && a.order != b.order:
	case len(a.nins) > 0 && len(b.nins) > 0 && !share(a.nins, b.nins):
	case strings.HasSuffix(a.born, "-01-01") && !share(a.phones, b.phones): // often a guessed birthday
	default:
		return sameName(a.name, b.name)
	}
	return false
}

// remember keeps a patient for the search, if there is enough to go on.
func (r *run) remember(i int, d map[string]any, born time.Time) {
	p := person{record: i, id: text(d, "id"), born: born.Format(time.DateOnly), sex: text(d, "gender"), name: nameWords(d)}
	if len(p.name) < 2 {
		return
	}
	if o := d["multipleBirthInteger"]; o != nil {
		p.order = fmt.Sprint(o)
	}
	for _, x := range objects(d, "identifier") {
		if v := strings.TrimSpace(text(x, "value")); slices.Contains(codes(x, "type"), "NIN") && ninForm.MatchString(v) {
			p.nins = append(p.nins, v)
		}
	}
	r.people = append(r.people, p)
}

// lookBack is how many earlier people with one birth date and two like names each person is compared with.
// It keeps a hostile file from using up the computer. A real group is far smaller.
const lookBack = 20

func (r *run) repeats(records []Record) {
	for phone, who := range r.phones {
		for _, w := range who {
			if at, ok := slices.BinarySearchFunc(r.people, w.record, func(p person, i int) int { return p.record - i }); ok {
				r.people[at].phones = append(r.people[at].phones, phone)
			}
		}
	}
	groups, match := map[string][]int{}, map[int]int{}
	for n, p := range r.people {
		var keys, sounds []string
		done := map[int]bool{} // people already compared through another pair of names
		for _, w := range p.name {
			sounds = append(sounds, sound(w))
		}
		for i, x := range sounds {
			for _, y := range sounds[:i] {
				x := x
				if x > y {
					x, y = y, x
				}
				if k := p.born + " " + x + " " + y; !slices.Contains(keys, k) {
					keys = append(keys, k)
				}
			}
		}
		for _, k := range keys {
			g := groups[k]
			for _, m := range g[max(0, len(g)-lookBack):] {
				if done[m] {
					continue
				}
				done[m] = true
				if maybeSame(r.people[m], p) {
					if _, ok := match[m]; !ok {
						match[m] = n
					}
					if _, ok := match[n]; !ok {
						match[n] = m
					}
				}
			}
			groups[k] = append(g, n)
		}
	}
	for n, p := range r.people {
		if m, ok := match[n]; ok {
			r.add(p.record, "NG-NAME-004", "name", "Compare it with "+records[r.people[m].record].Name+".")
		}
	}
}
