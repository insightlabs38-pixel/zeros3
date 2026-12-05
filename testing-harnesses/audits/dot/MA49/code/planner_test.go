package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"testing"
)

func ma49Rand(n int, seed int64) []byte {
	x := make([]byte, n)
	rand.New(rand.NewSource(seed)).Read(x)
	return x
}

func ma49Fixtures(tb testing.TB) [][]byte {
	tb.Helper()
	dir := os.Getenv("MA49_FIXTURES")
	if dir == "" {
		tb.Skip("MA49_FIXTURES is missing")
	}
	var out [][]byte
	for _, name := range []string{"lua.tar", "nginx.tar", "lua-next.tar"} {
		data, e := os.ReadFile(filepath.Join(dir, name))
		if e != nil {
			tb.Fatal(e)
		}
		out = append(out, bytes.Clone(data[49001:49001+362001]))
	}
	return out
}

func ma49RefineCase(tb testing.TB, n int, shape string) ([]dwDcoreOp, *dwDcoreIndex, []byte, [][]byte) {
	tb.Helper()
	a, b := ma49Rand(42000, 49), ma49Rand(400000, 50)
	if shape == "authentic" {
		files := ma49Fixtures(tb)
		a, b = files[0], files[1]
	}
	x, e := dwDcoreBuildIndex([][]byte{b}, dwDcoreDefaultParams())
	if e != nil {
		tb.Fatal(e)
	}
	lit := ma49Rand(650*n, 51)
	var target []byte
	ops := make([]dwDcoreOp, 0, 2*n)
	for k := range n {
		p := k * 41 % (len(a) - 163)
		ops = append(ops, dwDcoreOp{TPos: int64(len(target)), N: 163, Base: 0, Off: int64(p)})
		target = append(target, a[p:p+163]...)
		v := lit[k*650 : (k+1)*650]
		if shape != "unrelated" && k%3 != 2 {
			q := k * 1103 % (len(b) - 624)
			copy(v[11:635], b[q:q+624])
		}
		ops = append(ops, dwDcoreOp{TPos: int64(len(target)), N: int64(len(v)), Base: -1, Lit: v})
		target = append(target, v...)
	}
	return ops, x, target, [][]byte{a, b}
}
func ma49RefineOracle(ops []dwDcoreOp, x *dwDcoreIndex) ([]dwDcoreOp, int64) {
	o := make([]dwDcoreOp, 0, len(ops))
	var saved int64
	for _, v := range ops {
		if v.Base >= 0 || v.N < int64(x.p.Window+x.p.MinCopy) {
			o = append(o, v)
			continue
		}
		for _, r := range x.Match(v.Lit) {
			base := -1
			if r.Base >= 0 {
				base = 1
				saved += r.N
			}
			o = append(o, dwDcoreOp{TPos: v.TPos + r.TPos, N: r.N, Base: base, Off: r.Off, Lit: r.Lit})
		}
	}
	return o, saved
}
func TestMA49Refine(t *testing.T) {
	for _, s := range []string{"unrelated", "mixed", "authentic"} {
		for _, n := range []int{1, 7, 97, 767} {
			p, x, target, bases := ma49RefineCase(t, n, s)
			got, gs := authRefine(p, x, 1)
			want, ws := ma49RefineOracle(p, x)
			if !reflect.DeepEqual(got, want) || gs != ws || s == "mixed" && gs == 0 || s == "unrelated" && gs != 0 {
				t.Fatalf("s=%s n=%d got operations/saved %d/%d want %d/%d", s, n, len(got), gs, len(want), ws)
			}
			var out []byte
			for _, v := range got {
				if int64(len(out)) != v.TPos {
					t.Fatalf("noncontiguous operations s=%s n=%d", s, n)
				}
				if v.Base < 0 {
					out = append(out, v.Lit...)
				} else {
					out = append(out, bases[v.Base][v.Off:v.Off+v.N]...)
				}
			}
			if !bytes.Equal(out, target) {
				t.Fatalf("refinement changed bytes s=%s n=%d", s, n)
			}
			j, e := json.Marshal(got)
			if e != nil {
				t.Fatal(e)
			}
			t.Logf("MA49REFINE kind=%s n=%d ops=%d saves=%d opsha=%x reconstructed=%x", s, n, len(got), gs, sha256.Sum256(j), sha256.Sum256(out))
		}
	}
}

func ma49Manifest(v []byte, step int) manifestV1 {
	h := sha256.Sum256(v)
	out := manifestV1{TotalLength: int64(len(v)), ObjectSHA256: hex.EncodeToString(h[:])}
	for j := 0; j < len(v); j += step {
		p := v[j:min(len(v), j+step)]
		id := sha256.Sum256(p)
		out.Chunks = append(out.Chunks, chunkRef{SHA256: hex.EncodeToString(id[:]), Length: int64(len(p))})
	}
	return out
}

type ma49CostCase struct {
	m      *authMigrator
	target *authObj
	r      *authRecord
	blob   []byte
	pins   []int
}

func ma49CostFixture(n int, livePins bool) ma49CostCase {
	m := &authMigrator{refs: map[[32]byte]int{}, order: make([]*authObj, 4)}
	p := ma49Rand(n*125, 89)
	t := &authObj{sha: sha256.Sum256(p), man: ma49Manifest(p, 125)}
	for k := range m.order {
		b := ma49Rand(n*117, int64(k+411))
		m.order[k] = &authObj{sha: sha256.Sum256(b), man: ma49Manifest(b, 117), hasRec: livePins}
	}
	blob := append(bytes.Clone(p[:125]), bytes.Repeat([]byte{3}, 125)...)
	blob = append(blob, p[:125]...)
	rec := &authRecord{SHA: t.sha, Size: t.man.TotalLength, Gen: 1, Form: authFormDelta, Depth: 1,
		Bases: []xdBaseRef{{m.order[0].sha, m.order[0].man.TotalLength}}}
	for j := 0; j < len(blob); j += 125 {
		b := blob[j : j+125]
		rec.Pieces = append(rec.Pieces, authPiece{SHA: sha256.Sum256(b), Len: int64(len(b))})
	}
	m.refs[rec.Pieces[0].SHA] = 1
	return ma49CostCase{m, t, rec, blob, []int{0, 1, 0, 3}}
}
func TestMA49Pricing(t *testing.T) {
	for _, raw := range []bool{false, true} {
		q := ma49CostFixture(4093, false)
		c := newCompressor(!raw)
		f := ma49PriceAdapter(q.m, q.target, c)
		for i := range 17 {
			q.m.refs[q.r.Pieces[0].SHA] = i % 4
			q.m.order[i%4].hasRec = i%3 == 0
			got, e := f(q.r, q.blob, q.pins)
			want, v := q.m.deltaAddedBytes(q.target, q.r, q.blob, q.pins, c)
			if got != want || !errors.Is(e, v) {
				t.Fatalf("raw=%t i=%d got %d %v want %d %v", raw, i, got, e, want, v)
			}
			t.Logf("MA49COST raw=%t i=%d price=%d", raw, i, got)
		}
		// Construct a new target with an invalid digest; no partial cache may be reused.
		bad := *q.target
		bad.man.Chunks = append([]chunkRef(nil), bad.man.Chunks...)
		bad.man.Chunks[len(bad.man.Chunks)-1].SHA256 = "bad"
		f = ma49PriceAdapter(q.m, &bad, c)
		for range 2 {
			_, e := f(q.r, q.blob, q.pins)
			_, v := q.m.deltaAddedBytes(&bad, q.r, q.blob, q.pins, c)
			if e == nil || v == nil || e.Error() != v.Error() {
				t.Fatalf("manifest validation changed got %v want %v", e, v)
			}
		}
		badRec := *q.r
		badRec.Size = 0
		f = ma49PriceAdapter(q.m, q.target, c)
		if _, e := f(&badRec, q.blob, q.pins); !errors.Is(e, errAuthLimit) {
			t.Fatalf("invalid record changed error: %v", e)
		}
	}
}

var ma49PriceSink int64
var ma49OpSink []dwDcoreOp
var ma49BestSink *authCand

func BenchmarkMA49Refine(b *testing.B) {
	for _, s := range []string{"unrelated", "mixed", "authentic"} {
		for _, n := range []int{24, 384} {
			b.Run(s+"/"+strconv.Itoa(n), func(b *testing.B) {
				p, x, _, _ := ma49RefineCase(b, n, s)
				b.ReportAllocs()
				for b.Loop() {
					ma49OpSink, _ = authRefine(p, x, 1)
				}
			})
		}
	}
}
func BenchmarkMA49Price(b *testing.B) {
	for _, n := range []int{9, 1024, 4093} {
		for _, existing := range []bool{false, true} {
			b.Run(fmt.Sprintf("N%d/Existing%t", n, existing), func(b *testing.B) {
				q := ma49CostFixture(n, existing)
				c := newCompressor(false)
				b.ReportAllocs()
				for b.Loop() {
					f := ma49PriceAdapter(q.m, q.target, c)
					sum := int64(0)
					for i := range 8 {
						q.m.refs[q.r.Pieces[0].SHA] = i%2 + 1
						price, e := f(q.r, q.blob, q.pins)
						if e != nil {
							b.Fatal(e)
						}
						sum += price
					}
					ma49PriceSink = sum
				}
			})
		}
	}
}

func ma49BestFixture(tb testing.TB, kind string, workers int) (*authMigrator, *authObj, []byte, []uint64, []xdSrc, []int) {
	tb.Helper()
	bases := [][]byte{ma49Rand(330000, 93), ma49Rand(352000, 94), ma49Rand(389000, 95)}
	if kind == "authentic" {
		bases = ma49Fixtures(tb)
	}
	var target []byte
	for j := range 21 {
		b := bases[j%2]
		p := j * 11911 % (len(b) - 7489)
		target = append(target, b[p:p+7489]...)
		target = append(target, ma49Rand(21, int64(j+3001))...)
	}
	o := &authObj{sha: sha256.Sum256(target), man: ma49Manifest(target, 4096)}
	pol := AuthPolicy{MaxDepth: 3, MaxBases: 2, Candidates: 8, Workers: workers, PriceCurrentStorage: true, FrameSpan: 64 << 10}
	m := &authMigrator{ctx: context.Background(), pol: pol.norm(), refs: map[[32]byte]int{}, depth: map[int]int{},
		idx: &authIdxCache{budget: authIdxCacheBytes, m: map[[32]byte]*authIdxEnt{}}}
	var srcs []xdSrc
	var idxs []int
	for i, b := range bases {
		srcs = append(srcs, xdSrc{sha: sha256.Sum256(b), data: b})
		m.order = append(m.order, &authObj{sha: srcs[i].sha, man: ma49Manifest(b, 4096)})
		idxs = append(idxs, i)
	}
	return m, o, target, authFeatures(target, 16), srcs, idxs
}
func TestMA49Best(t *testing.T) {
	for _, s := range []string{"synthetic", "authentic"} {
		for _, w := range []int{1, 2} {
			m, o, v, sk, srcs, ids := ma49BestFixture(t, s, w)
			c := m.bestDelta(o, v, sk, srcs, ids)
			if c == nil || len(c.rec.Bases) != 2 {
				t.Fatalf("multi-base trial not exercised %s workers=%d: %v", s, w, c)
			}
			body, err := c.rec.marshal()
			if err != nil {
				t.Fatal(err)
			}
			t.Logf("MA49BEST kind=%s w=%d price=%d bases=%v blob=%x record=%x", s, w, c.added, c.plan.Bases, sha256.Sum256(c.blob), sha256.Sum256(body))
		}
	}
}
func TestMA49CompressorReset(t *testing.T) {
	// Alternate unrelated payload families and input order on one migrator.
	// The cold controls use a fresh workspace on every explicit candidate pass.
	for _, worker := range []int{1, 3} {
		m, o, v, sk, srcs, ids := ma49BestFixture(t, "authentic", worker)
		m.pol.PriceCurrentStorage = false
		collect := sha256.New()
		for i := range 4 {
			if i%2 == 1 {
				v = bytes.Clone(v)
				for j := 511; j < len(v); j += 5210 {
					v[j] ^= byte(i + 91)
				}
				o = &authObj{sha: sha256.Sum256(v), man: ma49Manifest(v, 4096)}
				sk = authFeatures(v, 16)
			}
			c := m.bestDelta(o, v, sk, srcs, ids)
			if c == nil {
				t.Fatal("no recompressed candidate")
			}
			wire, e := c.rec.marshal()
			if e != nil {
				t.Fatal(e)
			}
			fmt.Fprintf(collect, "%d %x %x\n", c.added, sha256.Sum256(c.blob), sha256.Sum256(wire))
		}
		t.Logf("MA49RECOMPRESSED workers=%d sha=%x", worker, collect.Sum(nil))
	}
}

func BenchmarkMA49Best(b *testing.B) {
	for _, s := range []string{"synthetic", "authentic"} {
		for _, current := range []bool{false, true} {
			b.Run(fmt.Sprintf("%s/Current%t", s, current), func(b *testing.B) {
				m, o, v, sk, srcs, ids := ma49BestFixture(b, s, 1)
				m.pol.PriceCurrentStorage = current
				for _, p := range srcs {
					if _, e := m.idx.get(p.sha, p.data, dwDcoreDefaultParams()); e != nil {
						b.Fatal(e)
					}
				}
				b.ReportAllocs()
				for b.Loop() {
					ma49BestSink = m.bestDelta(o, v, sk, srcs, ids)
					if ma49BestSink == nil {
						b.Fatal("no candidate")
					}
				}
			})
		}
	}
}
