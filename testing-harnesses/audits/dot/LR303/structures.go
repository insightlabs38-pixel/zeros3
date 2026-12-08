package main

import (
	"cmp"
	"slices"
	"strings"
)

func lcp303(a, b string) int {
	j := 0
	for j < min(len(a), len(b)) && a[j] == b[j] {
		j++
	}
	return j
}

type selector303 struct {
	key string
	t   tier
}

func bucket303(cur *tierResolver) (indexed *tierScopeIndex620, base tier, rows []selector303) {
	if cur.index620 == nil || cur.index620[scopeCurrent] == nil {
		return nil, 0, nil
	}
	indexed = cur.index620[scopeCurrent]
	base = indexed.fallback
	if b := indexed.buckets["b"]; b != nil {
		for p, v := range b.byPrefix {
			if p == "" {
				base = v
				continue
			}
			rows = append(rows, selector303{p, v})
		}
	}
	slices.SortFunc(rows, func(a, b selector303) int { return cmp.Compare(a.key, b.key) })
	return indexed, base, rows
}

func sharedStem303(cur *tierResolver) func(rootScope, string, string) tier {
	_, base, rows := bucket303(cur)
	if len(rows) == 0 {
		return cur.resolve
	}
	p := rows[0].key[:lcp303(rows[0].key, rows[len(rows)-1].key)]
	if p == "" {
		return cur.resolve
	}
	return func(s rootScope, b, k string) tier {
		if s == scopeCurrent && b == "b" && !strings.HasPrefix(k, p) {
			return base
		}
		return cur.resolve(s, b, k)
	}
}

type node303 struct {
	edge     string
	children []*node303
	set      bool
	value    tier
}

func (n *node303) child(b byte) (int, bool) {
	return slices.BinarySearchFunc(n.children, b, func(x *node303, y byte) int { return cmp.Compare(x.edge[0], y) })
}

func (n *node303) add(k string, t tier) {
	if k == "" {
		n.set, n.value = true, t
		return
	}
	i, found := n.child(k[0])
	if !found {
		n.children = slices.Insert(n.children, i, &node303{edge: k, set: true, value: t})
		return
	}
	nx := n.children[i]
	j := lcp303(k, nx.edge)
	if j == len(nx.edge) {
		nx.add(k[j:], t)
		return
	}
	p := &node303{edge: nx.edge[:j], children: []*node303{nx}}
	nx.edge = nx.edge[j:]
	n.children[i] = p
	p.add(k[j:], t)
}

func radix303(cur *tierResolver) func(rootScope, string, string) tier {
	_, base, rows := bucket303(cur)
	if len(rows) == 0 {
		return cur.resolve
	}
	r := &node303{set: true, value: base}
	for _, p := range rows {
		r.add(p.key, p.t)
	}
	return func(s rootScope, b, k string) tier {
		if s != scopeCurrent || b != "b" {
			return cur.resolve(s, b, k)
		}
		t, n := r.value, r
		for len(k) > 0 {
			i, ok := n.child(k[0])
			if !ok {
				break
			}
			n = n.children[i]
			if !strings.HasPrefix(k, n.edge) {
				break
			}
			k = k[len(n.edge):]
			if n.set {
				t = n.value
			}
		}
		return t
	}
}

// Prefix membership is [prefix, successor(prefix)) in raw lexicographic
// order. A prefix ending with maximal bytes still has a finite successor
// unless every byte is maximal; the latter interval extends to infinity.
func successor303(p string) (string, bool) {
	for j := len(p) - 1; j >= 0; j-- {
		if p[j] != 255 {
			return p[:j] + string([]byte{p[j] + 1}), true
		}
	}
	return "", false
}

type bound303 struct {
	at string
	t  tier
}
type event303 struct {
	at    string
	enter bool
	t     tier
}

func intervals303(cur *tierResolver) func(rootScope, string, string) tier {
	_, base, rows := bucket303(cur)
	if len(rows) == 0 {
		return cur.resolve
	}
	events := make([]event303, 0, len(rows)*2)
	for _, r := range rows {
		events = append(events, event303{r.key, true, r.t})
		if upper, ok := successor303(r.key); ok {
			events = append(events, event303{at: upper})
		}
	}
	slices.SortFunc(events, func(a, b event303) int {
		if k := cmp.Compare(a.at, b.at); k != 0 {
			return k
		}
		if a.enter == b.enter {
			return 0
		}
		if a.enter {
			return 1
		}
		return -1
	})
	out := make([]bound303, 0, len(events))
	stack := []tier{base}
	for i := 0; i < len(events); {
		at := events[i].at
		for i < len(events) && events[i].at == at {
			if events[i].enter {
				stack = append(stack, events[i].t)
			} else {
				stack = stack[:len(stack)-1]
			}
			i++
		}
		t := stack[len(stack)-1]
		if len(out) == 0 || out[len(out)-1].t != t {
			out = append(out, bound303{at, t})
		}
	}
	return func(s rootScope, b, k string) tier {
		if s != scopeCurrent || b != "b" {
			return cur.resolve(s, b, k)
		}
		lo, hi := 0, len(out)
		for lo < hi {
			m := int(uint(lo+hi) >> 1)
			if k < out[m].at {
				hi = m
			} else {
				lo = m + 1
			}
		}
		if lo > 0 {
			return out[lo-1].t
		}
		return base
	}
}
