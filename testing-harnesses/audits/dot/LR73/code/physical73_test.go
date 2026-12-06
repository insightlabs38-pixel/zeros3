package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"sort"
	"strings"
	"testing"
	"time"
)

type policy73 struct {
	name  string
	mode  byte
	force bool
	limit int
}

var policies73 = []policy73{
	{"stock", raw73, false, 0},
	{"exact", exact73, false, 32}, {"exact-forced", exact73, true, 32},
	{"shape", shape73, false, 32}, {"shape-forced", shape73, true, 32},
	{"by-kind", lane73, false, 0},
	{"ref-transpose2", shufRefs73, false, 2}, {"ref-transpose3", shufRefs73, false, 3}, {"ref-transpose4", shufRefs73, false, 4},
	{"ref-atom2", dictRefs73, false, 2}, {"ref-atom3", dictRefs73, false, 3}, {"ref-atom4", dictRefs73, false, 4},
	{"fragment-prefix", ordFrag73, false, -64}, {"fragment-dp", ordFrag73, false, 64}, {"fragment-dp-forced", ordFrag73, true, 64},
	{"ord-exact", ordExact73, false, 32}, {"ord-shape", ordShape73, false, 32}, {"ord-prior", ordShared73, false, 64},
	{"ord-exact-forced", ordExact73, true, 32}, {"ord-shape-forced", ordShape73, true, 32}, {"ord-prior-forced", ordShared73, true, 64},
	{"prior-shape", shared73, false, 64}, {"prior-shape-forced", shared73, true, 64},
}

type state73 struct {
	native                      physical71
	cuts                        []int
	head, dict                  [32]byte
	checked, selected, intended int
	proposeDelta                int
	planNS                      int64
	oracle                      int
}

func cat73(s state73) []byte {
	payload := cat72(state72{native: s.native, cuts: s.cuts})
	if s.dict != ([32]byte{}) {
		return append(append([]byte{1}, payload...), s.dict[:]...)
	}
	return append([]byte{0}, payload...)
}
func decodeCat73(t testing.TB, b []byte) ([32]byte, []byte, [][32]byte, []int, []int, [32]byte) {
	t.Helper()
	var dict [32]byte
	if len(b) < 1 || b[0] > 1 {
		t.Fatal("template catalog gate")
	}
	if b[0] == 1 {
		if len(b) < 34 {
			t.Fatal("template catalog dictionary")
		}
		copy(dict[:], b[len(b)-32:])
		b = b[:len(b)-32]
	}
	s, m, k, sz, c := readCat72(t, b[1:])
	return s, m, k, sz, c, dict
}
func keep73(b packSet71, s state73) []blob67 {
	have := map[[32]byte]bool{s.head: true, s.dict: true}
	for _, k := range s.native.ids {
		have[k] = true
	}
	var out []blob67
	for _, q := range b.list {
		if have[q.key] {
			out = append(out, q)
		}
	}
	return out
}
func write73(t testing.TB, store *packSet71, n native73, p policy73, shared []string, comp *packCompressor) state73 {
	t.Helper()
	s := state73{native: physical71{a: n.a, meta: n.meta}, cuts: n.cuts}
	last, j := 0, 0
	for i, b := range n.parts {
		end := n.cuts[i]
		for j < len(n.sig) && n.sig[j].lo < last {
			j++
		}
		k := j
		for k < len(n.sig) && n.sig[k].hi <= end {
			k++
		}
		s.checked += k - j
		if p.mode == raw73 && k > j && !store.seen[sha256.Sum256(b)] {
			s.oracle += elide73(t, comp, b, n.sig[j:k], last)
		}
		if p.mode != raw73 && (k > j || p.mode >= shufRefs73) {
			start := time.Now()
			var q []byte
			var refs int
			var e error
			if p.mode >= shufRefs73 {
				q, refs, e = packRefs73(b, p.mode, p.limit)
			} else if p.mode >= ordExact73 {
				q, refs, e = ordinal73(b, n.sig[j:k], selectLoc73(n.blobs, last, end), last, p.mode, shared, p.limit)
			} else {
				q, refs, e = codePart73(b, n.sig[j:k], last, p.mode, shared, p.limit)
			}
			if e != nil {
				t.Fatal(n.a.name, p.name, e)
			}
			if len(q) > 0 {
				b0, _ := comp.encode(b)
				orig := len(b0)
				b1, _ := comp.encode(q)
				next := len(b1)
				s.proposeDelta += next - orig
				s.intended += refs
				if p.force || next < orig {
					back, e := decodePart73(q, shared)
					if e != nil || !bytes.Equal(back, b) {
						t.Fatal(n.a.name, p.name, "component bytes", last, end, e)
					}
					s.selected += refs
					b = q
					if (p.mode == shared73 || p.mode == ordShared73) && s.dict == ([32]byte{}) {
						s.dict = store.add(dictionary73(shared))
					}
				}
			}
			s.planNS += time.Since(start).Nanoseconds()
		}
		s.native.ids = append(s.native.ids, store.add(b))
		s.native.sz = append(s.native.sz, len(b))
		last = end
		j = k
	}
	s.head = store.add(cat73(s))
	s.native.manifest = s.head
	return s
}
func names73(t testing.TB, p file67, h [32]byte) ([32]byte, []byte, [][32]byte, []int, []int, [32]byte) {
	t.Helper()
	return decodeCat73(t, read71(t, p, &replay67{p: p}, h))
}
func inPack73(t testing.TB, p file67, r *replay67, k [32]byte, sz int, dict [32]byte, cache *[]string) []byte {
	t.Helper()
	b := read71(t, p, r, k)
	if len(b) != sz {
		t.Fatal("template physical width")
	}
	if bytes.HasPrefix(b, magic73) && len(b) > len(magic73) && (b[len(magic73)] == shared73 || b[len(magic73)] == ordShared73) && len(*cache) == 0 {
		if dict == ([32]byte{}) {
			t.Fatal("missing template dictionary")
		}
		var e error
		*cache, e = parseDictionary73(read71(t, p, r, dict))
		if e != nil || len(*cache) == 0 {
			t.Fatal("template dictionary receipt", e)
		}
	}
	q, e := decodePart73(b, *cache)
	if e != nil {
		t.Fatal("stored template replay", e)
	}
	return q
}
func restore73(t testing.TB, p file67, x state73) (int64, int64) {
	t.Helper()
	r := &replay67{p: p}
	h, m, k, sizes, c, dict := decodeCat73(t, read71(t, p, r, x.head))
	var parts [][]byte
	var shared []string
	last := 0
	for i, key := range k {
		b := inPack73(t, p, r, key, sizes[i], dict, &shared)
		q, _, e := repIXSplitComp(b, repCLNumStreams)
		if e != nil || len(q) != c[i]-last {
			t.Fatal("width of restored native component", e)
		}
		parts = append(parts, b)
		last = c[i]
	}
	if full, e := repCLDecode(m, parts); e != nil || sha256.Sum256(full) != h || !bytes.Equal(full, x.native.a.buf) {
		t.Fatal(x.native.a.name, "exact CLR pack replay", e)
	}
	return r.bytes, r.reads
}
func price73(t testing.TB, p file67, x state73, n native73, warm bool, blobOnly bool) (int64, int64, int64, int64) {
	t.Helper()
	_, _, ks, sz, c, dict := names73(t, p, x.head)
	var have []string
	if warm && dict != ([32]byte{}) {
		var e error
		have, e = parseDictionary73(read71(t, p, &replay67{p: p}, dict))
		if e != nil {
			t.Fatal(e)
		}
	}
	total := c[len(c)-1]
	var want []byte
	for _, b := range n.parts {
		q, _, e := repIXSplitComp(b, repCLNumStreams)
		if e != nil {
			t.Fatal(e)
		}
		want = append(want, q...)
	}
	if len(want) != total {
		t.Fatal("native geometry total")
	}
	var reads, charged []int64
	var peak, fetches int64
	for i := 0; i < 96; i++ {
		low, high := 0, total
		if blobOnly && len(n.blobs) > 0 {
			low = n.blobs[0].pre
			high = n.blobs[len(n.blobs)-1].hi
		}
		start := low + i*max(0, high-low-4096)/95
		end := min(start+4096, high)
		r := &replay67{p: p}
		mem := have
		var seen []byte
		for j := sort.SearchInts(c, start+1); j < len(c); j++ {
			lo := 0
			if j > 0 {
				lo = c[j-1]
			}
			if lo >= end {
				break
			}
			b := inPack73(t, p, r, ks[j], sz[j], dict, &mem)
			q, _, e := repIXSplitComp(b, repCLNumStreams)
			if e != nil || len(q) != c[j]-lo {
				t.Fatal("normalized point piece", e)
			}
			seen = append(seen, q[max(start, lo)-lo:min(end, c[j])-lo]...)
		}
		if !bytes.Equal(seen, want[start:end]) {
			t.Fatal("normalized point query")
		}
		charged = append(charged, r.bytes)
		reads = append(reads, r.reads)
		peak = max(peak, r.bytes)
		fetches += r.reads
	}
	sort.Slice(charged, func(i, j int) bool { return charged[i] < charged[j] })
	sort.Slice(reads, func(i, j int) bool { return reads[i] < reads[j] })
	return charged[91], reads[91], peak, fetches
}
func TestLR73Archive(t *testing.T) {
	hs := hist72(t)
	if len(hs) == 0 {
		t.Fatal("no archives")
	}
	ns := make([]string, 0, len(hs))
	for n := range hs {
		ns = append(ns, n)
	}
	sort.Strings(ns)
	fmt.Println("TPL73\tfamily\tpolicy\tversions\tpack_B\tallocated_B\tlatest_B\tlatest_allocated_B\tlatest_retrainfree_B\tframes\tappend\twhole_read_B\twhole_requests\tcold95_B\tcold95_requests\twarm95_B\twarm95_requests\tcold_max_B\tcold_sum_requests\tdict_bytes\tcomplete_signatures\tproposed_signatures\tselected_signatures\tproposal_delta_B\tplanner_ns\toracle_B\tblob_cold95_B\tblob_cold95_requests")
	cache := map[[32]byte]native73{}
	for _, f := range ns {
		history := hs[f]
		versions := make([]native73, len(history))
		for i, a := range history {
			sum := sha256.Sum256(a.buf)
			q, ok := cache[sum]
			if !ok {
				q = nativeAsset73(t, a)
				cache[sum] = q
			}
			versions[i] = q
		}
		for _, mode := range policies73 {
			if allowed := os.Getenv("LR73_MODES"); allowed != "" && !strings.Contains(","+allowed+",", ","+mode.name+",") {
				continue
			}
			var store packSet71
			var ss []state73
			n0 := 0
			var checked, intended, saved, delta, budget int
			var us int64
			oracle := 0
			comp := newPackCompressor()
			var shared []string
			if mode.mode == shared73 || mode.mode == ordShared73 {
				shared = keys73(versions[0].sig, shape73, mode.limit, 3)
				budget = len(dictionary73(shared))
			}
			for _, v := range versions {
				n0 = len(store.list)
				x := write73(t, &store, v, mode, shared, comp)
				checked += x.checked
				intended += x.intended
				saved += x.selected
				delta += x.proposeDelta
				us += x.planNS
				oracle += x.oracle
				ss = append(ss, x)
			}
			p := openPack67(t, store.list)
			var b, r int64
			for _, x := range ss {
				a, c := restore73(t, p, x)
				b += a
				r += c
			}
			x, n := ss[len(ss)-1], versions[len(versions)-1]
			j := openPack67(t, keep73(store, x))
			restore73(t, j, x)
			retire := j.size
			if x.dict != ([32]byte{}) {
				var solo packSet71
				y := write73(t, &solo, n, policy73{"shape", shape73, false, 32}, nil, comp)
				a := openPack67(t, solo.list)
				restore73(t, a, y)
				retire = a.size
				a.close()
			}
			cb, cr, cm, ct := price73(t, p, x, n, false, false)
			wb, wr, _, _ := price73(t, p, x, n, true, false)
			gb, gr, _, _ := price73(t, p, x, n, false, true)
			fmt.Printf("TPL73\t%s\t%s\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\n", f, mode.name, len(ss), p.size, stored71(t, p.f), j.size, stored71(t, j.f), retire, len(x.cuts), len(store.list)-n0, b, r, cb, cr, wb, wr, cm, ct, budget, checked, intended, saved, delta, us, oracle, gb, gr)
			j.close()
			p.close()
		}
	}
}
