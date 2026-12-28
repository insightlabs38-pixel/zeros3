package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"testing"
	"time"
)

type span2715 struct {
	pack   int32
	lo, hi uint64
}

func spanPages2715(in []span2715, sz uint64) (pages int, runs int) {
	q := append([]span2715(nil), in...)
	for i := range q {
		q[i].lo /= sz
		q[i].hi = (q[i].hi + sz - 1) / sz
	}
	sort.Slice(q, func(i, j int) bool {
		if q[i].pack != q[j].pack {
			return q[i].pack < q[j].pack
		}
		return q[i].lo < q[j].lo
	})
	var prev span2715
	for i, x := range q {
		if i == 0 || x.pack != prev.pack || x.lo > prev.hi {
			runs++
			pages += int(x.hi - x.lo)
			prev = x
			continue
		}
		if x.hi > prev.hi {
			pages += int(x.hi - prev.hi)
			prev.hi = x.hi
		}
	}
	return
}

func TestBacklogManifestStage2727(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	root := t.TempDir()
	s, e := OpenStore(root)
	must(e)
	defer s.Close()
	must(s.CreateBucket("fixture"))
	src := "/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/src"
	var keys []string
	var bodies [][]byte
	var group []TransactionChange
	flush := func() {
		if len(group) > 0 {
			_, e := s.Transact(t.Context(), TransactionRequest{Version: 1, Do: group})
			must(e)
			group = nil
		}
	}
	must(filepath.WalkDir(src, func(p string, d os.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if len(keys) >= 1200 {
			return filepath.SkipAll
		}
		if !d.Type().IsRegular() || filepath.Ext(p) != ".go" {
			return nil
		}
		v, e := os.ReadFile(p)
		if e != nil {
			return e
		}
		if len(v) == 0 || len(v) > 64<<10 {
			return nil
		}
		k, e := filepath.Rel(src, p)
		if e != nil {
			return e
		}
		keys = append(keys, k)
		bodies = append(bodies, v)
		group = append(group, TransactionChange{Put: "s3://fixture/" + k, Base64: v})
		if len(group) >= 128 {
			flush()
		}
		return nil
	}))
	flush()
	if len(keys) != 1200 {
		t.Fatal("actual source count")
	}
	var interleaved, meta, data []compactCandidate
	seen := map[[32]byte]bool{}
	var roots [][32]byte
	var refs [][][32]byte
	for i, k := range keys {
		o, e := s.lookupObject("fixture", k)
		must(e)
		m, raw, e := s.readManifestSHA(o.manifestUUID, o.manifestSHA256)
		must(e)
		if sha256.Sum256(raw) != o.manifestSHA256 {
			t.Fatal("exact native manifest")
		}
		var row [][32]byte
		for _, ref := range m.Chunks {
			id, e := decodeHexSHA256(ref.SHA256)
			must(e)
			row = append(row, id)
			if !seen[id] {
				c := compactCandidate{sum: id, size: ref.Length}
				data = append(data, c)
				interleaved = append(interleaved, c)
				seen[id] = true
			}
		}
		if !seen[o.manifestSHA256] {
			c := compactCandidate{sum: o.manifestSHA256, size: int64(len(raw))}
			meta = append(meta, c)
			interleaved = append(interleaved, c)
			seen[o.manifestSHA256] = true
		}
		roots = append(roots, o.manifestSHA256)
		refs = append(refs, row)
		_, v, e := s.GetObject("fixture", k)
		must(e)
		if !bytes.Equal(v, bodies[i]) {
			t.Fatal("source")
		}
	}
	for _, arm := range []struct {
		name   string
		groups [][]compactCandidate
	}{{"interleaved", [][]compactCandidate{interleaved}}, {"meta-run", [][]compactCandidate{append(append([]compactCandidate(nil), meta...), data...)}}, {"meta-pack", [][]compactCandidate{meta, data}}} {
		positions := map[[32]byte]span2715{}
		var stored int64
		at := time.Now()
		for pack, batch := range arm.groups {
			path, _, e := s.stagePack(tierWarm, batch, s.casRead, nil, newBlockCompressor(true, 0))
			must(e)
			info, _, e := verifyPackFileWhile(path, func(x packEntry, v, _ []byte) bool {
				if seen[x.sha] {
					if sha256.Sum256(v) != x.sha {
						t.Fatal("exact staged plaintext")
					}
					n := uint64(x.stored) + uint64(x.recHdr())
					positions[x.sha] = span2715{int32(pack), x.off, x.off + n}
				}
				return true
			})
			must(e)
			stored += info.size
			must(os.Remove(path))
		}
		if len(positions) != len(seen) {
			t.Fatal("exact staged row coverage", len(positions), len(seen))
		}
		t.Logf("actual arm=%s physical packs=%d stored bytes=%d stage+verify=%s original distinct=%d", arm.name, len(arm.groups), stored, time.Since(at), len(positions))
		for _, sz := range []uint64{16 << 10, 64 << 10} {
			for _, start := range []int{0, 500} {
				var a []span2715
				for _, id := range roots[start : start+500] {
					a = append(a, positions[id])
				}
				p, r := spanPages2715(a, sz)
				t.Logf("actual arm=%s LIST start=%d page=%d union=%d runs=%d", arm.name, start, sz, p, r)
			}
			for _, stride := range []int{1, 11} {
				var a []span2715
				separate := 0
				for i := 0; i < 100; i++ {
					j := i * stride
					row := []span2715{positions[roots[j]]}
					for _, id := range refs[j] {
						row = append(row, positions[id])
					}
					p, _ := spanPages2715(row, sz)
					separate += p
					a = append(a, row...)
				}
				p, r := spanPages2715(a, sz)
				t.Logf("actual arm=%s whole stride=%d page=%d union=%d runs=%d nonshared sum=%d", arm.name, stride, sz, p, r, separate)
			}
		}
	}
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(fmt.Sprint(v.Issues))
	}
}
