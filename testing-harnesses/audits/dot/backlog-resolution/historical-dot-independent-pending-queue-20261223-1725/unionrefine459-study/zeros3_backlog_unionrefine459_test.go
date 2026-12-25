package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestBacklogUnionRefine459(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_251_ROOT")
	read := func(p string) []byte {
		b, e := os.ReadFile(filepath.Join(root, p))
		if e != nil || len(b) < 256<<10 {
			t.Fatal(p, e, len(b))
		}
		return b
	}
	a := read("wholetrace47/corpus/f6020da0439d4ae0cfb017bd66b943afba88cefd.go.txt")
	b := read("wholetrace47/corpus/410606201f1b97f87b007ecedd0cd6629031b185.go.txt")
	c := read("wholetrace47/corpus/8ac0aa78d7a14b41367e2120a29530ae62e2fdc3.go.txt")
	x := read("elf116-corpus/rg-14.1.1.elf")
	y := read("elf116-corpus/rg-15.0.0.elf")
	z := read("elf116-corpus/rg-15.1.0.elf")
	cldr := read("ingest84/corpus/real-cldr-crd-concat")
	// Genuine chronological artifacts as controls; complementary target
	// is explicitly synthetic composition of exact slices from distinct sources.
	compose := func(a, b []byte) []byte {
		n := min(1<<20, len(a)/2, len(b)/2)
		return append(append(bytes.Clone(a[:n]), b[n:2*n]...), a[n:n+n/2]...)
	}
	for _, f := range []struct {
		name string
		data [][]byte
	}{
		{"Go-actual", [][]byte{a, b, c}},
		{"ELF-actual", [][]byte{x, y, z}},
		{"composed", [][]byte{a[:2<<20], cldr[:2<<20], compose(a, cldr), compose(x, y), x[:2<<20], y[:2<<20]}},
	} {
		t.Run(f.name, func(t *testing.T) {
			for i, b := range f.data {
				t.Logf("object=%d bytes=%d sha=%x", i, len(b), sha256.Sum256(b))
			}
			for _, mode := range []bool{false, true} {
				backlogUnion459 = mode
				backlogUnion459Builds.Store(0)
				backlogUnion459Adds.Store(0)
				dir := t.TempDir()
				s, e := OpenStore(dir)
				if e != nil {
					t.Fatal(e)
				}
				defer func() { s.Close() }()
				if e = s.CreateBucket("b"); e != nil {
					t.Fatal(e)
				}
				s.writeBinaryManifests = true
				if e = s.ensureFeature(agFeature); e != nil {
					t.Fatal(e)
				}
				for i, b := range f.data {
					done := s.beginOp()
					ing, e := s.ingestStream(bytes.NewReader(b), true, ingestOptions{size: int64(len(b)), overlapFlush: true})
					if e == nil {
						_, e = s.commitIngested("b", fmt.Sprintf("v/%d", i), ing, "application/octet-stream", nil, putCondition{})
					}
					done()
					if e != nil {
						t.Fatal(e)
					}
				}
				pol := OptimizePolicy{AuthPolicy: AuthPolicy{Apply: true, AllowDelta: true, Order: "oldest", MaxBases: 3, Candidates: 4, Workers: 2, MaxDepth: 3}, Profile: "archive", Discovery: "sketch", Locality: []int{0, 32}, FastReencode: true}
				pol.noPlanCache = true
				at := time.Now()
				r, e := s.AuthorityOptimize(t.Context(), pol)
				dt := time.Since(at)
				if e != nil || r.Failed != 0 {
					t.Fatal(e, r.Failed)
				}
				if _, e = s.placeAuthorityArchive(t.Context(), 0, false, 0, 0, 0); e != nil {
					t.Fatal(e)
				}
				if e = s.Close(); e != nil {
					t.Fatal(e)
				}
				s, e = OpenStore(dir)
				if e != nil {
					t.Fatal(e)
				}
				l, p := o447Bytes(t, dir)
				for i, b := range f.data {
					o447Check(t, s, fmt.Sprintf("v/%d", i), b)
				}
				o447Deep(t, s)
				var rangeTime time.Duration
				for j := 0; j < 96; j++ {
					i := j % len(f.data)
					b := f.data[i]
					n := 4096
					if j%2 == 0 {
						n = 65536
					}
					off := int64((j*97123 + 19) % (len(b) - n))
					_, m, e := s.headServed("b", fmt.Sprintf("v/%d", i))
					if e != nil {
						t.Fatal(e)
					}
					at = time.Now()
					got, e := s.readServedRange(m, off, off+int64(n))
					rangeTime += time.Since(at)
					if e != nil || !bytes.Equal(got, b[off:off+int64(n)]) {
						t.Fatal("exact range", e)
					}
				}
				t.Logf("union=%t builds=%d new_options=%d total_options=%d planned=%d deltas=%d applied=%d physical=%d logical=%d duration=%s range=%s read_model4k=%.3f read_model_whole=%.3f", mode, backlogUnion459Builds.Load(), backlogUnion459Adds.Load(), r.Options, r.Planned.Bytes, r.Planned.Deltas, r.Applied, p, l, dt, rangeTime, r.Planned.Cold4KUS, r.Planned.WholeUS)
			}
		})
	}
	backlogUnion459 = false
}
