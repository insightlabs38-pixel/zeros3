package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
	"unsafe"
)

// Test-only exact narrow encodings. Whole option falls back to existing wide
// representation if any field is outside the representable interval.
type narrow440Copy struct {
	tpos, n, off uint32
	base         int32
}
type narrow440Prog struct {
	off, n uint32
	base   int32
}

func pack440Copy(cs []rgCopy) []narrow440Copy {
	for _, c := range cs {
		if c.tpos < 0 || c.tpos > math.MaxUint32 || c.n < 0 || c.n > math.MaxUint32 || c.off < 0 || c.off > math.MaxUint32 {
			return nil
		}
	}
	q := make([]narrow440Copy, len(cs))
	for i, c := range cs {
		q[i] = narrow440Copy{uint32(c.tpos), uint32(c.n), uint32(c.off), c.base}
	}
	return q
}
func pack440Prog(ps []rgProgOp) []narrow440Prog {
	for _, p := range ps {
		if p.off < 0 || p.off > math.MaxUint32 {
			return nil
		}
	}
	q := make([]narrow440Prog, len(ps))
	for i, p := range ps {
		q[i] = narrow440Prog{uint32(p.off), p.n, p.base}
	}
	return q
}
func first440Copy(cs []narrow440Copy, a int64) int {
	lo, hi := 0, len(cs)
	for lo < hi {
		m := int(uint(lo+hi) >> 1)
		if int64(cs[m].tpos)+int64(cs[m].n) <= a {
			lo = m + 1
		} else {
			hi = m
		}
	}
	return lo
}
func from440Copy(cs []narrow440Copy, a int64, h int) int {
	if h > len(cs) || h > 0 && int64(cs[h-1].tpos)+int64(cs[h-1].n) > a {
		return first440Copy(cs, a)
	}
	for k := h; k < min(h+8, len(cs)); k++ {
		if int64(cs[k].tpos)+int64(cs[k].n) > a {
			return k
		}
	}
	return h + first440Copy(cs[h:], a)
}

type clip440 struct {
	base   int32
	lo, hi int64
}

func wide440Read(cs []rgCopy, a, b int64, h int, fn func(clip440)) int {
	k := rgFirstCopyFrom(cs, a, h)
	for i := k; i < len(cs) && cs[i].tpos < b; i++ {
		c := cs[i]
		lo, hi := max(a, c.tpos), min(b, c.tpos+c.n)
		fn(clip440{c.base, c.off + lo - c.tpos, c.off + hi - c.tpos})
	}
	return k
}
func narrow440Read(cs []narrow440Copy, a, b int64, h int, fn func(clip440)) int {
	k := from440Copy(cs, a, h)
	for i := k; i < len(cs) && int64(cs[i].tpos) < b; i++ {
		c := cs[i]
		pos, n, off := int64(c.tpos), int64(c.n), int64(c.off)
		lo, hi := max(a, pos), min(b, pos+n)
		fn(clip440{c.base, off + lo - pos, off + hi - pos})
	}
	return k
}
func expand440Prog(p []narrow440Prog, target []byte, bases [][]byte) []dwDcoreOp {
	ops := make([]dwDcoreOp, len(p))
	var pos int64
	for i, q := range p {
		n := int64(q.n)
		off := int64(q.off)
		if pos+n > int64(len(target)) {
			return nil
		}
		ops[i] = dwDcoreOp{TPos: pos, N: n, Base: int(q.base)}
		if q.base < 0 {
			ops[i].Base, ops[i].Lit = -1, target[pos:pos+n]
		} else if int(q.base) >= len(bases) || off+n > int64(len(bases[q.base])) {
			return nil
		} else {
			ops[i].Off = off
		}
		pos += n
	}
	if pos != int64(len(target)) {
		return nil
	}
	return ops
}
func equal440Ops(a, b []dwDcoreOp) bool {
	if (a == nil) != (b == nil) || len(a) != len(b) {
		return false
	}
	for i, x := range a {
		y := b[i]
		if x.TPos != y.TPos || x.N != y.N || x.Base != y.Base || x.Off != y.Off || !bytes.Equal(x.Lit, y.Lit) {
			return false
		}
	}
	return true
}
func TestBacklogOptionNarrow440(t *testing.T) {
	if unsafe.Sizeof(narrow440Copy{}) != 16 || unsafe.Sizeof(narrow440Prog{}) != 12 {
		t.Fatal("geometry")
	}
	// Explicit larger-than-32-bit fallback, plus sums crossing the 32-bit bound.
	if pack440Copy([]rgCopy{{tpos: 1 << 32, n: 1}}) != nil || pack440Prog([]rgProgOp{{off: 1 << 32, n: 1}}) != nil || pack440Prog([]rgProgOp{{off: -1, n: 1}}) != nil {
		t.Fatal("wide fallback")
	}
	edge := []rgCopy{{tpos: math.MaxUint32 - 1, n: 3, off: math.MaxUint32 - 1, base: 1}}
	narrow := pack440Copy(edge)
	if from440Copy(narrow, 1<<32, 0) != rgFirstCopyFrom(edge, 1<<32, 0) {
		t.Fatal("widened sum")
	}
	root := os.Getenv("ZEROS3_BACKLOG_251_ROOT")
	families := []struct {
		name  string
		paths []string
	}{
		{"Go", []string{"wholetrace47/corpus/f6020da0439d4ae0cfb017bd66b943afba88cefd.go.txt", "wholetrace47/corpus/410606201f1b97f87b007ecedd0cd6629031b185.go.txt", "wholetrace47/corpus/acf2bf82de896654b4f975ba9620f85de9106e7e.go.txt"}},
		{"ELF", []string{"elf116-corpus/rg-14.1.1.elf", "elf116-corpus/rg-15.0.0.elf", "elf116-corpus/rg-15.1.0.elf"}},
		{"DLL", []string{"clr112-corpus/newtonsoft.json-13.0.2.dll", "clr112-corpus/newtonsoft.json-13.0.3.dll", "clr112-corpus/newtonsoft.json-13.0.4.dll"}},
		{"DEX", []string{"dex111-corpus/loop-20300.dex", "dex111-corpus/loop-20301.dex", "dex111-corpus/loop-20302.dex"}},
	}
	for _, f := range families {
		t.Run(f.name, func(t *testing.T) {
			s, e := OpenStore(t.TempDir())
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			if e = s.CreateBucket("b"); e != nil {
				t.Fatal(e)
			}
			raw := map[[32]byte][]byte{}
			for i, p := range f.paths {
				b, e := os.ReadFile(filepath.Join(root, p))
				if e != nil {
					t.Fatal(e)
				}
				raw[sha256.Sum256(b)] = b
				done := s.beginOp()
				ing, e := s.ingestStream(bytes.NewReader(b), true, ingestOptions{size: int64(len(b))})
				if e == nil {
					_, e = s.commitIngested("b", fmt.Sprintf("v/%d", i), ing, "application/octet-stream", nil, putCondition{})
				}
				done()
				if e != nil {
					t.Fatal(e)
				}
			}
			var graph *rgGraph
			pol := OptimizePolicy{AuthPolicy: AuthPolicy{AllowDelta: true, Order: "oldest", MaxDepth: 2, MaxBases: 2, Candidates: 3, Workers: 2, MinSaving: .01, ReserveFreeBytes: 128 << 20}, Profile: "mixed", Algorithm: "global", Discovery: "sketch", observeDiscovery: func(g *rgGraph, v int32, found rgCandSet) { graph = g }}
			rep, e := s.AuthorityOptimize(t.Context(), pol)
			if e != nil || rep.Failed != 0 || graph == nil {
				t.Fatal(e)
			}
			var ncopy, nprog, oldCopy, newCopy, oldProg, newProg int64
			expanded, refused := 0, 0
			var copyPairs []struct {
				wide   []rgCopy
				narrow []narrow440Copy
				size   int64
			}
			for _, nd := range graph.nodes {
				for _, o := range nd.opts {
					if len(o.copies) > 0 {
						q := pack440Copy(o.copies)
						if q == nil {
							continue
						}
						for i, c := range q {
							w := rgCopy{int64(c.tpos), int64(c.n), int64(c.off), c.base}
							if w != o.copies[i] {
								t.Fatal("copy roundtrip")
							}
						}
						ncopy += int64(len(q))
						oldCopy += int64(len(q)) * int64(unsafe.Sizeof(rgCopy{}))
						newCopy += int64(len(q)) * 16
						copyPairs = append(copyPairs, struct {
							wide   []rgCopy
							narrow []narrow440Copy
							size   int64
						}{o.copies, q, nd.size})
						for i := range 256 {
							a := int64(i*97123+17) % nd.size
							b := min(nd.size, a+4096)
							var wide, narrow []clip440
							h := wide440Read(o.copies, a, b, 0, func(x clip440) { wide = append(wide, x) })
							k := narrow440Read(q, a, b, 0, func(x clip440) { narrow = append(narrow, x) })
							if h != k || !slices.Equal(wide, narrow) {
								t.Fatal("copy model differs")
							}
						}
					}
					if len(o.prog) > 0 {
						q := pack440Prog(o.prog)
						if q == nil {
							continue
						}
						for i, p := range q {
							if (rgProgOp{int64(p.off), p.n, p.base}) != o.prog[i] {
								t.Fatal("program roundtrip")
							}
						}
						target := raw[nd.sha]
						var bases [][]byte
						order := o.enc
						if order == nil {
							order = o.bases
						}
						for _, idx := range order {
							bases = append(bases, raw[graph.nodes[idx].sha])
						}
						wideOps := rgProgOps(o.prog, target, bases)
						narOps := expand440Prog(q, target, bases)
						if wideOps == nil {
							refused++
						} else {
							expanded++
						}
						if !equal440Ops(wideOps, narOps) {
							t.Fatal("program expansion differs")
						}
						nprog += int64(len(q))
						oldProg += int64(len(q)) * 16
						newProg += int64(len(q)) * 12
					}
				}
			}
			for k := range 5 {
				for j := range 2 {
					narrow := (j+k)%2 == 1
					var checksum uint64
					start := time.Now()
					for _, p := range copyPairs {
						h := 0
						for i := range 2048 {
							a := int64(i*97123+17) % p.size
							b := min(p.size, a+4096)
							fn := func(c clip440) { checksum += uint64(c.base) + uint64(c.lo) + uint64(c.hi) }
							if narrow {
								h = narrow440Read(p.narrow, a, b, h, fn)
							} else {
								h = wide440Read(p.wide, a, b, h, fn)
							}
						}
					}
					t.Logf("family=%s repeat=%d narrow=%t model_wall=%s checksum=%d", f.name, k, narrow, time.Since(start), checksum)
				}
			}
			t.Logf("family=%s actual_copy_rows=%d wide_copy=%d narrow_copy=%d actual_prog_rows=%d wide_prog=%d narrow_prog=%d expanded=%d refused=%d plan_bytes=%d", f.name, ncopy, oldCopy, newCopy, nprog, oldProg, newProg, expanded, refused, rep.Planned.Bytes)
			if r, e := s.Verify(true); e != nil || !r.OK() {
				t.Fatal(e, r.Issues)
			}
		})
	}
}
