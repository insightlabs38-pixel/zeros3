package sidecar

import (
	"bufio"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"
)

func TestActualProofCache5221(t *testing.T) {
	f, e := os.Open(os.Getenv("ZS_RECEIPT5216"))
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 65536), 4<<20)
	capacities := []int{0, 16 << 10, 64 << 10, 256 << 10}
	caches := map[int]map[string]*proofCache5221{}
	for _, c := range capacities {
		caches[c] = map[string]*proofCache5221{}
	}
	cases := 0
	for sc.Scan() {
		var x struct {
			Store, Phase string
			Rows         []struct{ Key, SHA string }
		}
		if e = json.Unmarshal(sc.Bytes(), &x); e != nil {
			t.Fatal(e)
		}
		var expected []rangeRow5216
		var ops []operation
		for _, r := range x.Rows {
			b, e := hex.DecodeString(r.SHA)
			if e != nil || len(b) != 32 {
				t.Fatal(e)
			}
			var d digest
			copy(d[:], b)
			expected = append(expected, rangeRow5216{r.Key, d})
			ops = append(ops, makeOp(r.Key+"\x00", d, false))
		}
		slices.SortFunc(expected, func(a, b rangeRow5216) int { return strings.Compare(a.Key, b.Key) })
		s := newSidecar()
		if e = s.apply(ops); e != nil {
			t.Fatal(e)
		}
		if _, e = s.commit(); e != nil {
			t.Fatal(e)
		}
		n := len(expected)
		k := func(i int) string {
			if i == n {
				return ""
			}
			return expected[i].Key
		}
		for _, cap := range capacities {
			cache := caches[cap][x.Store]
			if cache == nil {
				cache = newProofCache5221(cap)
				caches[cap][x.Store] = cache
			}
			// Same exact query ranges over all phases; mix adjacent and scattered,
			// repeated local windows and a broad control.
			var ordinary, compact, advert, refs, peak int
			for round := 0; round < 3; round++ {
				for _, q := range [][2]string{{k(n / 4), k(n/4 + 8)}, {k(n/4 + 4), k(n/4 + 12)}, {k(n / 2), k(n/2 + 32)}, {k(n / 3), k(n/3 + 64)}, {k(n / 4), k(n/4 + 8)}, {"bytes/", "bytes0"}, {"~", ""}} {
					p, e := rangeBuild5216(s, q[0], q[1])
					if e != nil {
						t.Fatal(e)
					}
					plain := rangeEncode5216(p)
					known := cache.known()
					wire := compactProof5221(p, known)
					var want []rangeRow5216
					for _, r := range expected {
						if r.Key >= q[0] && (q[1] == "" || r.Key < q[1]) {
							want = append(want, r)
						}
					}
					usedBefore := cache.used
					before := cache.l.Len()
					// Wrong root and trailing bytes are refused without changes.
					wrong := p.Root
					wrong[0] ^= 1
					if _, _, e = cache.verify(wire, wrong, q[0], q[1], 8<<20, 8<<20, 10000); e == nil || cache.used != usedBefore || cache.l.Len() != before {
						t.Fatal("refusal changed cache")
					}
					got, used, e := cache.verify(wire, p.Root, q[0], q[1], len(wire), len(plain), len(p.Nodes))
					if e != nil || !slices.Equal(want, got) || cache.used > cap {
						t.Fatal(cap, x.Phase, q, e, len(want), len(got), cache.used)
					}
					if used > 0 {
						stale := newProofCache5221(cap)
						if _, _, e = stale.verify(wire, p.Root, q[0], q[1], len(wire), len(plain), len(p.Nodes)); e == nil || stale.used != 0 {
							t.Fatal("stale inventory accepted")
						}
						fallback := compactProof5221(p, nil)
						if got, _, e = stale.verify(fallback, p.Root, q[0], q[1], len(fallback), len(plain), len(p.Nodes)); e != nil || !slices.Equal(got, want) {
							t.Fatal("fallback", e)
						}
					}
					ordinary += len(plain)
					compact += len(wire)
					advert += 4 + 32*len(known)
					refs += used
					peak = max(peak, cache.used)
				}
			}
			fmt.Printf("cached store=%s phase=%s capacity=%d ordinary=%d compact=%d full_advert=%d references=%d charged_peak=%d exact=true\n", x.Store, x.Phase, cap, ordinary, compact, advert, refs, peak)
		}
		cases++
	}
	if sc.Err() != nil || cases != 10 {
		t.Fatal(cases, sc.Err())
	}
}
