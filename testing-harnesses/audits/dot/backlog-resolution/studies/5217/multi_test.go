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

func TestActualUnion5217(t *testing.T) {
	f, e := os.Open(os.Getenv("ZS_RECEIPT5216"))
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 65536), 4<<20)
	cases := 0
	for sc.Scan() {
		var x struct {
			Store, Phase string
			Rows         []struct{ Key, SHA string }
		}
		if e = json.Unmarshal(sc.Bytes(), &x); e != nil {
			t.Fatal(e)
		}
		expected := make([]rangeRow5216, 0, len(x.Rows))
		ops := make([]operation, 0, len(x.Rows))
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
		_, _, full, e := s.verify()
		if e != nil {
			t.Fatal(e)
		}
		n := len(expected)
		key := func(i int) string {
			if i == n {
				return ""
			}
			return expected[i].Key
		}
		groups := map[string][]interval5217{"empty": nil, "full": {{"", ""}}}
		for _, c := range []int{1, 8, 32, 128} {
			var g []interval5217
			for i := 0; i < c; i++ {
				j := i * n / c
				g = append(g, interval5217{key(j), key(j + 1)})
			}
			groups[fmt.Sprint("scatter", c)] = g
		}
		var adjacent, overlap []interval5217
		for i := n / 4; i < n/4+32; i++ {
			adjacent = append(adjacent, interval5217{key(i), key(i + 1)})
			overlap = append(overlap, interval5217{key(i), key(i + 4)})
		}
		groups["adjacent32"] = adjacent
		groups["overlap32"] = overlap
		groups["absent-duplicate"] = []interval5217{{"~", ""}, {"~", ""}, {"!", "!"}, {"bytes/", "bytes0"}, {"bytes/", "bytes0"}}
		names := make([]string, 0, len(groups))
		for k := range groups {
			names = append(names, k)
		}
		slices.Sort(names)
		for _, name := range names {
			q := groups[name]
			var want []rangeRow5216
			for _, r := range expected {
				for _, v := range q {
					if r.Key >= v.Lo && (v.Hi == "" || r.Key < v.Hi) {
						want = append(want, r)
						break
					}
				}
			}
			var sepBytes int
			for _, v := range q {
				p, e := rangeBuild5216(s, v.Lo, v.Hi)
				old, oe := rangeBuildOld5216(s, v.Lo, v.Hi)
				if oe != nil || !slices.Equal(rangeEncodeOld5216(old), rangeEncode5216(p)) {
					t.Fatal("single wire identity", name, v, oe)
				}
				if e != nil {
					t.Fatal(e)
				}
				sepBytes += len(rangeEncode5216(p))
			}
			p, e := multiBuild5217(s, q, len(q))
			if e != nil {
				t.Fatal(e)
			}
			wire := rangeEncode5216(p)
			got, e := multiVerify5217(wire, p.Root, q, len(q), len(wire), len(p.Nodes))
			if e != nil || !slices.Equal(want, got) {
				t.Fatal(name, e, len(want), len(got))
			}
			shuffled := slices.Clone(q)
			slices.Reverse(shuffled)
			other, e := multiBuild5217(s, shuffled, len(q))
			if e != nil || !slices.Equal(rangeEncode5216(other), wire) {
				t.Fatal("order dependent", name)
			}
			if len(q) > 1 && len(wire) > sepBytes {
				t.Fatal("union larger than separate", name)
			}
			if len(q) > 0 {
				if _, e = multiVerify5217(wire, p.Root, q, len(q)-1, len(wire), len(p.Nodes)); e == nil {
					t.Fatal("range-count budget")
				}
			}
			if len(p.Nodes) > 0 {
				bad := p
				bad.Nodes = slices.Clone(p.Nodes[:len(p.Nodes)-1])
				if _, e = multiVerify5217(rangeEncode5216(bad), p.Root, q, len(q), 8<<20, 100000); e == nil {
					t.Fatal("missing node")
				}
			}
			fmt.Printf("union store=%s phase=%s name=%s ranges=%d rows=%d union=%d separate=%d full=%d exact=true\n", x.Store, x.Phase, name, len(q), len(got), len(wire), sepBytes, full)
		}
		cases++
	}
	if sc.Err() != nil || cases != 10 {
		t.Fatal(cases, sc.Err())
	}
}
