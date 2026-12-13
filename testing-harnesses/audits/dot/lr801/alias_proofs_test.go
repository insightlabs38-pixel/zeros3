package main

import (
	"slices"
	"testing"
	"time"
)

// Match full metadata first, but never accept a match without checking
// every actual scheduled read identity in order. Repeated digests do not
// imply the same read took place or saw the same on-disk result.
func lr801ExactAliases(ms []wholeMember, p *wholePlan, minBytes int64) []int32 {
	if len(ms) < 2 || len(p.reads) == len(p.seqR) {
		return nil
	}
	type key struct {
		want  [32]byte
		total int64
		n     int
	}
	first := map[key]int32{}
	var leader []int32
	for i, m := range ms {
		if len(m.refs) < 4 || m.total < minBytes {
			continue
		}
		k := key{m.want, m.total, len(m.refs)}
		if z, ok := first[k]; ok {
			if leader == nil {
				leader = make([]int32, len(ms))
				for j := range leader {
					leader[j] = -1
				}
			}
			leader[i] = z
			leader[z] = z
		} else {
			first[k] = int32(i)
		}
	}
	if leader == nil {
		return nil
	}
	var total int
	for j, l := range leader {
		if l == int32(j) {
			total += len(ms[j].refs)
		}
	}
	slab := make([]int32, total)
	seq := make([][]int32, len(ms))
	for j, l := range leader {
		if l != int32(j) {
			continue
		}
		n := len(ms[j].refs)
		seq[j] = slab[:0:n]
		slab = slab[n:]
	}
	for q, j := range p.seqM {
		if leader[j] == int32(j) {
			seq[j] = append(seq[j], p.seqR[q])
		}
	}
	offsets := make([]int, len(ms))
	for q, j := range p.seqM {
		l := leader[j]
		if l < 0 || l == int32(j) {
			continue
		}
		o := offsets[j]
		offsets[j]++
		if o >= len(seq[l]) || seq[l][o] != p.seqR[q] {
			leader[j] = -1
		}
	}
	for j, l := range leader {
		if l == int32(j) || offsets[j] != len(ms[j].refs) {
			leader[j] = -1
		}
	}
	return leader
}

// An analysis-only prefix trie measured on actual selected read IDs.
// Equality of chunk digests alone is deliberately not sufficient.
func lr801PrefixBound(tbl *digestTable, ms []wholeMember, p *wholePlan) int64 {
	if len(p.reads) == len(p.seqR) {
		return 0
	}
	type edge struct{ prev, read int32 }
	nodes := make([]int32, len(ms))
	trie := map[edge]int32{}
	var bytes int64
	for i, j := range p.seqM {
		k := edge{nodes[j], p.seqR[i]}
		if z, ok := trie[k]; ok {
			nodes[j] = z
			bytes += tbl.lens[p.reads[k.read]]
		} else {
			nodes[j] = int32(len(trie) + 1)
			trie[k] = nodes[j]
		}
	}
	return bytes
}

func TestLR801ProofAliasesRequireExactReadIDs(t *testing.T) {
	var a wholeMember
	a.refs = []uint32{1, 2, 3, 4}
	a.total = 4 << 20
	b := a
	b.total++
	c := a
	c.want[0] = 1
	ms := []wholeMember{a, a, a, a, b, c}
	p := &wholePlan{}
	for i := range 4 {
		for j := range ms {
			id := int32(i)
			if j == 2 && i == 1 {
				id = 4
			}
			p.seqM = append(p.seqM, uint32(j))
			p.seqR = append(p.seqR, id)
		}
	}
	p.reads = []uint32{1, 2, 3, 4, 2}
	if got := lr801ExactAliases(ms, p, 1<<20); !slices.Equal(got, []int32{-1, 0, -1, 0, -1, -1}) {
		t.Fatal(got)
	}
}
func TestLR801NaturalAliasCeiling(t *testing.T) {
	cm0, f0 := lr800Input(t, "LR790_CMAKE_0")
	cm1, f1 := lr800Input(t, "LR790_CMAKE_1")
	cu0, _ := lr800Input(t, "LR790_CURL_0")
	cu1, _ := lr800Input(t, "LR790_CURL_1")
	// Large ordinary members only in this probe. Select deterministically.
	var names []string
	for n, a := range f0 {
		if len(a) >= 1<<20 && f1[n] != nil {
			names = append(names, n)
		}
	}
	slices.Sort(names)
	for _, lane := range []struct {
		name       string
		parts      [][]byte
		controlled bool
		partial    bool
	}{
		{"release-tars-and-members", [][]byte{cm0, cm1, cu0, cu1}, false, false},
		{"unchanged-archive-aliases", [][]byte{cm0, cm1, cm0, cu0, cu1, cu0, cm0, cm1}, true, false},
		{"controlled-common-prefix", nil, false, true},
	} {
		t.Run(lane.name, func(t *testing.T) {
			s, e := OpenStore(t.TempDir())
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			if e = s.CreateBucket("b"); e != nil {
				t.Fatal(e)
			}
			tab := newDigestTable(0)
			var ms []wholeMember
			add := func(d []byte) { ms = append(ms, lr800Add(t, s, tab, len(ms), d)) }
			for _, d := range lane.parts {
				add(d)
			}
			if lane.partial {
				ms = append(ms, lr800Add(t, s, tab, len(ms), cm0, cu0))
				ms = append(ms, lr800Add(t, s, tab, len(ms), cm0, cu1))
			} else if !lane.controlled {
				for _, n := range names {
					add(f0[n])
					add(f1[n])
				}
			}
			for _, cap := range []int64{0, 1 << 20, 64 << 20} {
				p := planWhole(tab, ms, s.wholeOrder(tab, ms), cap)
				start := time.Now()
				leaders := lr801ExactAliases(ms, p, 1<<20)
				elapsed := time.Since(start)
				var matches int
				var saved, total int64
				for i, m := range ms {
					total += m.total
					if leaders != nil && leaders[i] >= 0 {
						matches++
						saved += m.total
					}
				}
				prefix := lr801PrefixBound(tab, ms, p)
				if prefix < saved || lane.partial && cap == 64<<20 && (matches != 0 || prefix == 0) {
					t.Fatal("prefix bounds", matches, prefix, saved)
				}
				if lane.controlled && cap == 64<<20 && matches == 0 {
					t.Fatal("no aliases in positive control")
				}
				if cap == 0 && matches != 0 {
					t.Fatal("claimed shared execution without read reuse")
				}
				t.Logf("LR801 %s budget=%d roots=%d aliases=%d upper_hash_bytes=%d/%d prefix_hash_bound=%d classify_ns=%d", lane.name, cap, len(ms), matches, saved, total, prefix, elapsed.Nanoseconds())
			}
		})
	}
}
