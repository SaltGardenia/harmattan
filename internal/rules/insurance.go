package rules

import (
	"fmt"
	"math/big"
	"time"
)

// span is a stretch of time. An open side is the zero time; end is the first moment after it.
type span struct{ start, end time.Time }

func (r *run) span(p map[string]any) span {
	var s span
	if t, _, ok := r.date(text(p, "start")); ok {
		s.start = t
	}
	if t, exact, ok := r.date(text(p, "end")); ok {
		s.end = end(t, text(p, "end"), exact)
	}
	return s
}

// served says when something was done: one day, or a period.
func (r *run) served(d map[string]any, day, period string) (span, bool) {
	if s := text(d, day); s != "" {
		t, exact, ok := r.date(s)
		return span{t, end(t, s, exact)}, ok
	}
	p, _ := d[period].(map[string]any)
	s := r.span(p)
	return s, !s.start.IsZero()
}

func (r *run) claim(i int, d map[string]any) {
	if mistaken(d) || text(d, "status") == "cancelled" {
		return
	}
	finished := text(d, "use") == "claim"
	known := map[string]bool{}
	for _, x := range objects(d, "diagnosis") {
		if n := number(x["sequence"]); n != nil {
			known[n.RatString()] = true
		}
	}
	if finished && len(objects(d, "diagnosis")) == 0 {
		r.add(i, "NG-INS-007", "diagnosis", "")
	}

	type when struct {
		span
		at string
	}
	var days []when
	items := objects(d, "item")
	foreign := false
	abroad := func(m map[string]any, at string) {
		if c := text(m, "currency"); c != "" && c != "NGN" && !foreign {
			foreign = true
			r.addAt(i, "NG-INS-005", "currency", at+".currency", "")
		}
	}
	sum, whole := new(big.Rat), len(items) > 0
	total, _ := d["total"].(map[string]any)
	for n, x := range items {
		at := fmt.Sprintf("item[%d]", n)
		if s, ok := r.served(x, "servicedDate", "servicedPeriod"); ok {
			days = append(days, when{s, at})
		}
		seqs, _ := x["diagnosisSequence"].([]any)
		for _, v := range seqs {
			if q := number(v); q != nil && len(known) > 0 && !known[q.RatString()] {
				r.addAt(i, "NG-INS-006", "item", at+".diagnosisSequence", "")
				break
			}
		}
		price, _ := x["unitPrice"].(map[string]any)
		net, _ := x["net"].(map[string]any)
		abroad(price, at+".unitPrice")
		abroad(net, at+".net")
		got := number(net["value"])
		if got == nil || text(net, "currency") != text(total, "currency") {
			whole = false
		} else {
			sum.Add(sum, got)
		}
		each := number(price["value"])
		if got == nil || each == nil || text(net, "currency") != text(price, "currency") || len(objects(x, "detail")) > 0 {
			continue
		}
		amount, _ := x["quantity"].(map[string]any)
		want, sure := new(big.Rat).Set(each), true
		for _, by := range []any{amount["value"], x["factor"]} {
			if by == nil {
				continue // FHIR counts a missing quantity or factor as one
			}
			if f := number(by); f != nil {
				want.Mul(want, f)
			} else {
				sure = false
			}
		}
		if sure && apart(got, want, 1) {
			r.addAt(i, "NG-INS-003", "item", at+".net", "")
		}
	}
	abroad(total, "total")
	if all := number(total["value"]); all != nil && whole && apart(all, sum, len(items)) {
		r.addAt(i, "NG-INS-004", "total", "total", "")
	}
	if len(days) == 0 {
		if s, ok := r.served(d, "", "billablePeriod"); ok {
			days = append(days, when{s, "billablePeriod"})
		}
	}
	if finished {
		for _, x := range days {
			if x.start.After(r.now) {
				r.addAt(i, "NG-INS-008", "serviced", x.at, "")
				break
			}
		}
	}
	for n, x := range objects(d, "insurance") {
		if focal, _ := x["focal"].(bool); !focal {
			continue
		}
		cover, ok := r.follow(i, x["coverage"], "Coverage")
		if !ok || mistaken(cover.data) {
			continue
		}
		at, from := fmt.Sprintf("insurance[%d].coverage", n), i
		link, _ := x["coverage"].(map[string]any)
		if k, top := r.links[text(link, "reference")]; top && k >= 0 {
			from = k
		}
		if r.differ(i, d["patient"], from, cover.data["beneficiary"]) {
			r.addAt(i, "NG-INS-001", "insurance", at, "")
		}
		p, _ := cover.data["period"].(map[string]any)
		runs := r.span(p)
		for _, x := range days {
			if !runs.start.IsZero() && x.start.Before(date(runs.start)) || !runs.end.IsZero() && !x.start.Before(runs.end) || !runs.end.IsZero() && !x.end.IsZero() && x.end.After(runs.end) {
				r.addAt(i, "NG-INS-002", "insurance", at, "")
				break
			}
		}
	}
}

// apart reports whether two amounts differ by more than one kobo for each line.
func apart(a, b *big.Rat, lines int) bool {
	gap := new(big.Rat).Sub(a, b)
	return gap.Abs(gap).Cmp(big.NewRat(int64(lines), 100)) > 0
}
