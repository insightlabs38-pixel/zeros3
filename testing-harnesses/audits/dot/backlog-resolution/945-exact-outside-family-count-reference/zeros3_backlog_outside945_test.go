package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

type count945 map[[32]byte]int32
type projection945 struct {
	total  count945
	byBody map[[32]byte]count945
	roots  int
	edges  int
}

func add945(m count945, x manifestV1) error {
	seen := map[[32]byte]bool{}
	for _, c := range x.Chunks {
		sum, e := decodeHexSHA256(c.SHA256)
		if e != nil {
			return e
		}
		if !seen[sum] {
			m[sum]++
			seen[sum] = true
		}
	}
	return nil
}
func project945(s *Store) (projection945, error) {
	p := projection945{total: count945{}, byBody: map[[32]byte]count945{}}
	e := s.eachLiveManifest(nil, func(lm liveMan) error {
		sha, e := decodeHexSHA256(lm.man.ObjectSHA256)
		if e != nil {
			return e
		}
		if lm.man.TotalLength < 1 {
			return nil
		}
		p.roots++
		m := p.byBody[sha]
		if m == nil {
			m = count945{}
			p.byBody[sha] = m
		}
		uniq := count945{}
		if e = add945(uniq, lm.man); e != nil {
			return e
		}
		for sum, n := range uniq {
			m[sum] += n
			p.total[sum] += n
			p.edges++
		}
		return nil
	})
	return p, e
}
func (p projection945) scoped(g *rgGraph) count945 {
	sub := count945{}
	for id := range g.idx {
		for sum, n := range p.byBody[id] {
			sub[sum] += n
		}
	}
	return sub
}
func nativeCount945(g *rgGraph, k [32]byte) int32 {
	if n, ok := g.cid[k]; ok {
		return g.ext[n]
	}
	return g.extOnly[k]
}
func TestBacklogOutside945(t *testing.T) {
	w := os.Getenv("ZEROS3_BACKLOG_945_ROOT")
	a, e := os.ReadFile(filepath.Join(w, "wholetrace47/corpus/f6020da0439d4ae0cfb017bd66b943afba88cefd.go.txt"))
	if e != nil || len(a) < 1<<20 {
		t.Fatal(e)
	}
	b, e := os.ReadFile(filepath.Join(w, "ingest84/corpus/real-cldr-crd-concat"))
	if e != nil || len(b) < 1<<20 {
		t.Fatal(e)
	}
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	s.setRepMode(repModeOff)
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	const keys = 4096
	shared := os.Getenv("ZEROS3_945_SHARED") != ""
	key := func(i int) string { return fmt.Sprintf("family/%03d/item/%05d", i/64, i) }
	body := func(i, epoch int) []byte {
		// Genuine source regions with overlapping/aliased objects across families.
		id := (i + epoch*37) % 512
		raw := a
		if id%2 == 1 {
			raw = b
		}
		off := (id * 8191) % (len(raw) - (32 << 10))
		tail := raw[off : off+(32<<10)]
		if !shared {
			return tail
		}
		// Distinct bodies deliberately share a genuine fixed prefix. A
		// content-defined boundary inside it creates real cross-body pieces.
		begin := (id % 8) * 131071
		result := make([]byte, 0, 160<<10)
		result = append(result, b[begin:begin+(128<<10)]...)
		return append(result, tail...)
	}
	put := func(i, epoch int) {
		raw := body(i, epoch)
		done := s.beginOp()
		ing, err := s.ingestStream(bytes.NewReader(raw), true, ingestOptions{size: int64(len(raw)), overlapFlush: true})
		if err == nil {
			_, err = s.commitIngested("b", key(i), ing, "application/octet-stream", nil, putCondition{})
		}
		done()
		if err != nil {
			t.Fatal(err)
		}
	}
	for i := range keys {
		put(i, 0)
	}
	for i := 0; i < keys; i += 29 {
		put(i, 1)
	}
	if e = s.nsConsolidate(true); e != nil {
		t.Fatal(e)
	}
	for i := 0; i < keys; i += 31 {
		ent, m, e := s.headServed("b", key(i))
		if e != nil {
			t.Fatal(e)
		}
		got, e := s.readServedRange(m, 0, ent.size)
		epoch := 0
		if i%29 == 0 {
			epoch = 1
		}
		if e != nil || sha256.Sum256(got) != sha256.Sum256(body(i, epoch)) {
			t.Fatal("original current", i, e)
		}
	}
	v, e := s.Verify(true)
	if e != nil || !v.OK() {
		t.Fatal("deep", e, v.Issues)
	}
	records, e := s.authFiles()
	if e != nil || len(records) != 0 {
		t.Fatal("ordinary-only fixture", e, len(records))
	}
	runtime.GC()
	var ma, mb runtime.MemStats
	runtime.ReadMemStats(&ma)
	start := time.Now()
	p, e := project945(s)
	if e != nil {
		t.Fatal(e)
	}
	build := time.Since(start)
	runtime.ReadMemStats(&mb)
	t.Logf("projection945 keys=%d roots=%d distinct_bodies=%d distinct_chunks=%d edges=%d build=%s alloc=%d", keys, p.roots, len(p.byBody), len(p.total), p.edges, build, mb.TotalAlloc-ma.TotalAlloc)
	var matchedInterest int64
	for _, family := range []int{0, 3, 7, 8, 15, 17, 23, 30, 39, 48, 56, 63} {
		pol := OptimizePolicy{AuthPolicy: AuthPolicy{Bucket: "b", Prefix: fmt.Sprintf("family/%03d/", family), PriceCurrentStorage: true}, lean: true, noPlanCache: true}
		g, e := s.rgBuild(t.Context(), pol.norm())
		if e != nil {
			t.Fatal(e)
		}
		runtime.GC()
		runtime.ReadMemStats(&ma)
		start = time.Now()
		baseline := count945{}
		e = s.eachLiveManifest(nil, func(lm liveMan) error {
			sha, e := decodeHexSHA256(lm.man.ObjectSHA256)
			if e != nil {
				return e
			}
			if _, modeled := g.idx[sha]; modeled || lm.man.TotalLength < 1 {
				return nil
			}
			return add945(baseline, lm.man)
		})
		scan := time.Since(start)
		runtime.ReadMemStats(&mb)
		scanA := mb.TotalAlloc - ma.TotalAlloc
		if e != nil {
			t.Fatal(e)
		}
		runtime.GC()
		runtime.ReadMemStats(&ma)
		start = time.Now()
		sub := p.scoped(g)
		var sum int64
		for key := range g.cid {
			sum += int64(p.total[key] - sub[key])
		}
		project := time.Since(start)
		runtime.ReadMemStats(&mb)
		projA := mb.TotalAlloc - ma.TotalAlloc
		matchedInterest += sum
		for k, n := range p.total {
			if want := n - sub[k]; want < 0 || want != baseline[k] || want != nativeCount945(g, k) {
				t.Fatal("exact external count", family, k, want, baseline[k], nativeCount945(g, k))
			}
		}
		for k, n := range g.extOnly {
			if n != p.total[k]-sub[k] {
				t.Fatal("outside-only", family, k)
			}
		}
		for k, id := range g.cid {
			if g.ext[id] != p.total[k]-sub[k] {
				t.Fatal("current-interest", family, k)
			}
		}
		t.Logf("scope945 family=%d modeled=%d interest=%d outside_only=%d subkeys=%d countsum=%d scan=%s scanalloc=%d projected=%s projectedalloc=%d", family, len(g.idx), len(g.cid), len(g.extOnly), len(sub), sum, scan, scanA, project, projA)
		g.close()
	}
	if shared && matchedInterest == 0 {
		t.Fatal("shared-body interest fixture did not exercise nonzero external counts")
	}
}
