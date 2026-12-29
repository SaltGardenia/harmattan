package system

import (
	"encoding/json"
	"fmt"
	"math/big"
	"slices"
	"strings"
)

// differences lists the parts we sent that came back missing or changed.
// Anything the server added is fine. Its own labels (id, meta, narrative) are not compared.
func differences(sent, got map[string]any) []string {
	var out []string
	for _, k := range sorted(sent) {
		if k == "id" || k == "meta" || k == "text" {
			continue
		}
		compare(k, sent[k], got[k], &out)
	}
	return out
}

func compare(path string, sent, got any, out *[]string) {
	if got == nil {
		*out = append(*out, path+" was lost")
		return
	}
	switch s := sent.(type) {
	case map[string]any:
		g, ok := got.(map[string]any)
		if !ok {
			break
		}
		for _, k := range sorted(s) {
			compare(path+"."+k, s[k], g[k], out)
		}
		return
	case []any:
		g, ok := got.([]any)
		if !ok {
			break
		}
		for i, x := range s { // a list may come back in another order
			if slices.ContainsFunc(g, func(y any) bool { var d []string; compare("", x, y, &d); return len(d) == 0 }) {
				continue
			}
			at := fmt.Sprintf("%s[%d]", path, i)
			if i < len(g) {
				compare(at, x, g[i], out)
			} else {
				*out = append(*out, at+" was lost")
			}
		}
		return
	default:
		if same(path, sent, got) {
			return
		}
	}
	*out = append(*out, path+" was changed")
}

func same(path string, sent, got any) bool {
	if a, ok := number(sent); ok {
		b, ok := number(got)
		return ok && a.Cmp(b) == 0
	}
	a, ok := sent.(string)
	b, ok2 := got.(string)
	if !ok || !ok2 {
		return sent == got
	}
	if strings.HasSuffix(path, "reference") { // a server may write the link in full, or name a version
		b, _, _ = strings.Cut(b, "/_history/")
		return b == a || strings.HasSuffix(b, "/"+a)
	}
	return a == b
}

func number(v any) (*big.Rat, bool) {
	switch n := v.(type) {
	case json.Number:
		if len(n) > 40 || strings.ContainsAny(string(n), "eE") {
			return nil, false // too odd to be a dose, and slow to work out
		}
		return new(big.Rat).SetString(string(n))
	case float64:
		r := new(big.Rat)
		_, ok := r.SetString(fmt.Sprint(n))
		return r, ok
	}
	return nil, false
}

func sorted(m map[string]any) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	return keys
}
