package main

import (
	"crypto/sha256"
	"fmt"
	"math"
	"math/bits"
	"os"
	"testing"
)

func TestBacklogNativeDirectPackCoverReference3971(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	raw, e := os.ReadFile("/tmp/zs-base235/zeros3.go")
	must(e)
	d := t.TempDir()
	s, e := OpenStore(d)
	must(e)
	defer s.Close()
	const bodyN = 65536
	var hashes [][32]byte
	var bodies [][]byte
	for i := 0; i < 20; i++ {
		b := raw[i*bodyN : (i+1)*bodyN]
		h, e := s.casWrite(b)
		must(e)
		hashes = append(hashes, h)
		bodies = append(bodies, b)
	}
	rootOf := func(indices []int) *FileTreeRoot {
		w, e := s.fileTreeNew()
		must(e)
		op := FileTreeOp{Op: "put", Path: "/body"}
		for _, i := range indices {
			op.Chunks = append(op.Chunks, FileTreePiece{SHA256: fmt.Sprintf("%x", hashes[i]), Length: bodyN})
		}
		must(w.Apply(&op))
		r, e := w.Commit()
		must(e)
		must(w.Close())
		s.sealSegments()
		return r
	}
	seq := func(a, b int) []int {
		v := make([]int, b-a)
		for i := range v {
			v[i] = a + i
		}
		return v
	}
	roots := []*FileTreeRoot{rootOf(seq(0, 20)), rootOf(seq(0, 10)), rootOf(seq(8, 20))}
	// Distinct actual redundant raw packs with different incidence and actual
	// unrelated source bytes. Native pack checks/publishing, no forged index.
	layout := []struct {
		indices []int
		filler  int
	}{{seq(0, 20), 0}, {seq(0, 10), 1 << 20}, {seq(10, 20), 1 << 20}, {seq(3, 16), 0}, {seq(0, 7), 0}, {seq(13, 20), 0}}
	for i, v := range layout {
		pb, e := s.newPackBuilder(tierHot, nil, len(v.indices)+v.filler/bodyN)
		must(e)
		for _, j := range v.indices {
			pb.addEncoded(hashes[j], len(bodies[j]), bodies[j], packCodecRaw)
		}
		for off := 0; off < v.filler; off += bodyN {
			b := raw[(3+i)*1048576+off : (3+i)*1048576+off+bodyN]
			pb.addEncoded(sha256.Sum256(b), len(b), b, packCodecRaw)
		}
		path, entries, e := pb.Finish()
		must(e)
		_, e = s.publishPack(tierHot, path, entries)
		must(e)
	}
	st := s.packSnap()
	for i, r := range roots {
		needs, e := s.ftNeeds(r, nil)
		must(e)
		if len(needs) > 64 {
			t.Fatal("reference fixture bound")
		}
		type row struct {
			pack  int32
			cover uint64
			bytes int64
		}
		var rows []row
		by := map[int32]int{}
		var all uint64
		pref := map[int32]bool{}
		for j, n := range needs {
			ls := st.appendLocs(nil, n.sha)
			if len(ls) == 0 {
				continue
			}
			all |= uint64(1) << j
			loc, ok := st.lookup(n.sha)
			if !ok {
				t.Fatal("missing preferred")
			}
			pref[loc.pack] = true
			for _, l := range ls {
				k, ok := by[l.pack]
				if !ok {
					p := st.packs[l.pack]
					if p.open {
						t.Fatal("open pack")
					}
					k = len(rows)
					by[l.pack] = k
					rows = append(rows, row{pack: l.pack, bytes: p.size})
				}
				rows[k].cover |= uint64(1) << j
			}
		}
		if len(rows) > 20 || all == 0 {
			t.Fatal("reference bound")
		}
		var preferredBytes, allBytes int64
		for _, p := range rows {
			allBytes += p.bytes
			if pref[p.pack] {
				preferredBytes += p.bytes
			}
		}
		var bestMask uint64
		best := int64(math.MaxInt64)
		for m := uint64(1); m < uint64(1)<<len(rows); m++ {
			var cov uint64
			var price int64
			for k, p := range rows {
				if m>>k&1 != 0 {
					cov |= p.cover
					price += p.bytes
				}
			}
			if cov == all && price < best {
				best, bestMask = price, m
			}
		}
		var greedyMask, cov uint64
		var greedy int64
		for cov != all {
			idx := -1
			bestCount := 0
			var price int64
			for k, p := range rows {
				if greedyMask>>k&1 != 0 {
					continue
				}
				n := bits.OnesCount64(p.cover &^ cov)
				if n == 0 {
					continue
				}
				if idx < 0 || p.bytes*int64(bestCount) < price*int64(n) {
					idx, bestCount, price = k, n, p.bytes
				}
			}
			if idx < 0 {
				t.Fatal("uncovered")
			}
			greedyMask |= uint64(1) << idx
			cov |= rows[idx].cover
			greedy += rows[idx].bytes
		}
		if best > preferredBytes || best > greedy || greedy > allBytes {
			t.Fatal("cover cost")
		}
		for _, m := range []uint64{bestMask, greedyMask} {
			for j, n := range needs {
				if all>>j&1 == 0 {
					continue
				}
				found := false
				for _, l := range st.appendLocs(nil, n.sha) {
					if m>>by[l.pack]&1 == 0 {
						continue
					}
					p := st.packs[l.pack]
					body, e := os.ReadFile(p.path)
					must(e)
					if int64(len(body)) != p.size {
						t.Fatal("actual extent")
					}
					b, e := st.readPacked(n.sha, l)
					must(e)
					if len(b) != int(n.length) || sha256.Sum256(b) != n.sha {
						t.Fatal("direct chosen record")
					}
					found = true
					break
				}
				if !found {
					t.Fatal("cover gap")
				}
			}
		}
		t.Logf("root=%d named=%d indexed=%d candidatePacks=%d preferredPacks=%d preferredBytes=%d allBytes=%d exactPacks=%d exactBytes=%d greedyPacks=%d greedyBytes=%d", i, len(needs), bits.OnesCount64(all), len(rows), len(pref), preferredBytes, allBytes, bits.OnesCount64(bestMask), best, bits.OnesCount64(greedyMask), greedy)
	}
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
}
