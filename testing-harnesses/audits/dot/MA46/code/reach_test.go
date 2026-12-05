package main

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"testing"
)

type ma46Graph struct {
	recs      []*authRecord
	manifests []manifestV1
	byID      map[[32]byte]*authRecord
}

func ma46Digest(class byte, i int) [32]byte {
	var b [9]byte
	b[0] = class
	binary.LittleEndian.PutUint64(b[1:], uint64(i))
	return sha256.Sum256(b[:])
}
func ma46Fixture(n, pieces int) ma46Graph {
	graph := ma46Graph{recs: make([]*authRecord, n), manifests: make([]manifestV1, 0, n+n/7), byID: make(map[[32]byte]*authRecord, n)}
	for i := range graph.recs {
		p := make([]authPiece, pieces+i%3)
		for j := range p {
			p[j] = authPiece{SHA: ma46Digest('P', (i/2)*(pieces+3)+j), Len: int64(16384 + (j%13)*512)}
		}
		r := &authRecord{SHA: ma46Digest('R', i), Size: 200000 + int64(i), Form: authFormPin, Gen: 1, Pieces: p}
		var total int64
		for _, piece := range p {
			total += piece.Len
		}
		r.Size = total
		if i%5 != 0 {
			r.Size = 200000 + int64(i)
			prior := graph.recs[i-1]
			r.Form = authFormDelta
			r.Depth = prior.Depth + 1
			r.Bases = []xdBaseRef{{prior.SHA, prior.Size}}
			if i%5 == 3 {
				another := graph.recs[i-3]
				r.Bases = append(r.Bases, xdBaseRef{another.SHA, another.Size})
			}
		}
		graph.recs[i] = r
		graph.byID[r.SHA] = r
	}
	for i := n - 1; i >= 0; i-- {
		r := graph.recs[i]
		m := manifestV1{ObjectSHA256: hex.EncodeToString(r.SHA[:]), TotalLength: r.Size}
		graph.manifests = append(graph.manifests, m)
		if i%7 == 0 {
			graph.manifests = append(graph.manifests, m)
		}
	}
	return graph
}

func ma46Lab(g ma46Graph) (*authReachCtx, *reachabilityResult) {
	res := &reachabilityResult{authPresent: true, authRoots: map[[32]byte]bool{}}
	s := &Store{}
	s.auth.mayHave.Store(true)
	a := &authReachCtx{
		s: s, res: res, files: map[[32]byte]bool{}, recs: map[[32]byte]*authRecord{},
		visited: map[[32]byte]bool{}, faulty: map[[32]byte]bool{}, live: map[[32]byte]bool{}, depth: map[[32]byte]int{},
	}
	for k, r := range g.byID {
		a.files[k] = true
		a.recs[k] = r
	}
	return a, res
}

func ma46Visit(a *authReachCtx, g ma46Graph, observer bool, accept func([32]byte, int64), display func([]chunkRef)) int {
	var observed int
	for _, m := range g.manifests {
		if ma46Observe(a, m, observer, accept, display) {
			observed++
		}
	}
	a.finish()
	return observed
}

func ma46Expected(g ma46Graph) ([][32]byte, []int64, int64, int) {
	var k [][32]byte
	var v []int64
	var logical int64
	touched := map[[32]byte]bool{}
	var visit func(*authRecord)
	visit = func(r *authRecord) {
		if touched[r.SHA] {
			return
		}
		for _, b := range r.Bases {
			visit(g.byID[b.SHA])
		}
		touched[r.SHA] = true
		logical += r.Size
		for _, p := range r.Pieces {
			k = append(k, p.SHA)
			v = append(v, p.Len)
		}
	}
	for _, man := range g.manifests {
		sum, _ := decodeHexSHA256(man.ObjectSHA256)
		visit(g.byID[sum])
	}
	return k, v, logical, len(touched)
}

func TestMA46ReachExact(t *testing.T) {
	for _, n := range []int{1, 5, 29, 342} {
		for _, observer := range []bool{false, true} {
			g := ma46Fixture(n, 16)
			a, res := ma46Lab(g)
			ks, ls, logical, live := ma46Expected(g)
			var i, views int
			h := sha256.New()
			count := ma46Visit(a, g, observer, func(k [32]byte, v int64) {
				if i >= len(ks) || k != ks[i] || v != ls[i] {
					t.Fatalf("ordered exact reference mismatch %d/%d", i, len(ks))
				}
				i++
				h.Write(k[:])
				var x [8]byte
				binary.LittleEndian.PutUint64(x[:], uint64(v))
				h.Write(x[:])
			}, func(rows []chunkRef) {
				for j, row := range rows {
					at := i - len(rows) + j
					if row.SHA256 != hex.EncodeToString(ks[at][:]) || row.Length != ls[at] {
						t.Fatalf("observer changed position %d", at)
					}
				}
				views += len(rows)
			})
			if count != len(g.manifests) || i != len(ks) || res.AuthLogicalBytes != logical || len(res.AuthLive) != live || res.AuthFaults != 0 || res.AuthFiles != n {
				t.Fatalf("count=%d wanted=%d emitted=%d/%d live=%d/%d logical=%d/%d", count, len(g.manifests), i, len(ks), len(res.AuthLive), live, res.AuthLogicalBytes, logical)
			}
			if (observer && views != i) || (!observer && views != 0) {
				t.Fatalf("observer %t visits %d references %d", observer, views, i)
			}
			for i := 1; i < len(res.AuthLive); i++ {
				if res.AuthLive[i-1] >= res.AuthLive[i] {
					t.Fatal("live file order")
				}
			}
			t.Logf("MA46REACH roots=%d n=%d refs=%d observed=%t wire=%x", count, n, i, observer, h.Sum(nil))
		}
	}
}

func TestMA46ReachFallback(t *testing.T) {
	for _, observer := range []bool{false, true} {
		g := ma46Fixture(5, 8)
		a, res := ma46Lab(g)
		m := g.manifests[0]
		m.TotalLength++
		if ma46Observe(a, m, observer, func([32]byte, int64) { t.Fatal("fallback emitted a wanted piece") }, func([]chunkRef) { t.Fatal("fallback called an observer") }) {
			t.Fatal("mismatching manifest was handled")
		}
		m.ObjectSHA256 = fmt.Sprintf("%x", ma46Digest('N', 7))
		if ma46Observe(a, m, observer, func([32]byte, int64) { t.Fatal("absent record emitted a wanted piece") }, func([]chunkRef) { t.Fatal("absent record called an observer") }) {
			t.Fatal("absent record was handled")
		}
		a.finish()
		if res.AuthFaults != 1 || len(res.AuthLive) != 0 || len(res.AuthOrphans) != 4 {
			t.Fatalf("fault outcome %+v", res)
		}
	}
}

var ma46BenchSink int

func BenchmarkMA46Reach(b *testing.B) {
	for _, sh := range []struct{ n, p int }{{128, 8}, {2048, 16}, {8192, 32}} {
		g := ma46Fixture(sh.n, sh.p)
		for _, obs := range []bool{false, true} {
			b.Run(fmt.Sprintf("%d/%d/observer=%t", sh.n, sh.p, obs), func(b *testing.B) {
				b.ReportAllocs()
				for b.Loop() {
					a, r := ma46Lab(g)
					tbl := newDigestTable(sh.n)
					ma46Visit(a, g, obs, func(k [32]byte, n int64) { tbl.put(k, n) }, func(ref []chunkRef) { ma46BenchSink = len(ref) })
					ma46BenchSink = tbl.len() + len(r.AuthLive)
				}
			})
		}
	}
}

// Scan tables retain their established latest-length rule. The fixture is an
// in-memory accounting test, not a damaged serialized record or a deletion.
func TestMA46ReachLengths(t *testing.T) {
	for _, observer := range []bool{false, true} {
		g := ma46Fixture(5, 8)
		k := ma46Digest('Q', 41)
		g.recs[4].Pieces[0] = authPiece{SHA: k, Len: 123}
		g.recs[4].Pieces[1] = authPiece{SHA: k, Len: 456}
		a, _ := ma46Lab(g)
		tbl := newDigestTable(64)
		var exact []int64
		ma46Visit(a, g, observer, func(sum [32]byte, n int64) {
			tbl.put(sum, n)
			if sum == k {
				exact = append(exact, n)
			}
		}, func([]chunkRef) {})
		i := tbl.find(k)
		if len(exact) != 2 || exact[0] != 123 || exact[1] != 456 || i < 0 || tbl.lens[i] != 456 {
			t.Fatalf("observer=%t lengths=%v index=%d", observer, exact, i)
		}
	}
}
