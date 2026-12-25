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

func TestBacklogSQLite445(t *testing.T) {
	root := os.Getenv("ZEROS3_SQLITE445_CORPUS")
	if root == "" {
		t.Fatal("generate actual SQLite corpus first")
	}
	for _, ps := range []int{4096, 16384} {
		t.Run(fmt.Sprint(ps), func(t *testing.T) {
			var data [][]byte
			for i := range 4 {
				path := filepath.Join(root, fmt.Sprintf("p%d-%d.sqlite", ps, i))
				b, e := os.ReadFile(path)
				if e != nil {
					t.Fatal(e)
				}
				data = append(data, b)
				t.Logf("fixture=%s bytes=%d sha=%x", path, len(b), sha256.Sum256(b))
			}
			for _, arm := range []string{"cdc", "delta", "representation"} {
				t.Run(arm, func(t *testing.T) {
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
					for i, b := range data {
						done := s.beginOp()
						ing, e := s.ingestStream(bytes.NewReader(b), true, ingestOptions{size: int64(len(b)), overlapFlush: true})
						if e == nil {
							_, e = s.commitIngested("b", fmt.Sprintf("db/%d", i), ing, "application/octet-stream", nil, putCondition{})
						}
						done()
						if e != nil {
							t.Fatal(e)
						}
					}
					at := time.Now()
					if arm != "cdc" {
						r, e := s.AuthorityOptimize(t.Context(), OptimizePolicy{AuthPolicy: AuthPolicy{Apply: true, Order: "newest", AllowDelta: true, AllowRep: arm == "representation", MaxDepth: 3, Workers: 2}, Profile: "archive", FastReencode: true})
						if e != nil || r.Failed != 0 {
							t.Fatal(e, r.Failed)
						}
						t.Logf("plan arm=%s bytes=%d deltas=%d reps=%d", arm, r.Planned.Bytes, r.Planned.Deltas, r.Planned.Reps)
					}
					if _, e = s.placeAuthorityArchive(t.Context(), 0, false, 0, archiveMinBenefit, 0); e != nil {
						t.Fatal(e)
					}
					optimize := time.Since(at)
					if e = s.Close(); e != nil {
						t.Fatal(e)
					}
					s, e = OpenStore(dir)
					if e != nil {
						t.Fatal(e)
					}
					l, p := o445Bytes(t, dir)
					for i, b := range data {
						o445Check(t, s, fmt.Sprintf("db/%d", i), b)
						r, e := s.authLoad(sha256.Sum256(b))
						if e != nil {
							t.Fatal(e)
						}
						if r != nil {
							kind := repKind(0)
							if r.Root != nil {
								raw, e := s.casRead(r.Root.Rep)
								if e != nil {
									t.Fatal(e)
								}
								o, e := unmarshalRep(raw, repProdLimits)
								if e != nil {
									t.Fatal(e)
								}
								kind = o.Kind
							}
							t.Logf("arm=%s db=%d form=%d depth=%d rep_kind=%d", arm, i, r.Form, r.Depth, kind)
						}
					}
					o445Deep(t, s)
					for _, n := range []int{4096, 65536} {
						for rep := range 3 {
							var a, z runtime.MemStats
							runtime.ReadMemStats(&a)
							at = time.Now()
							for j := range 96 {
								i := j % len(data)
								b := data[i]
								off := int64((j*97123 + 19) % (len(b) - n))
								_, m, e := s.headServed("b", fmt.Sprintf("db/%d", i))
								if e != nil {
									t.Fatal(e)
								}
								p, e := s.readServedRange(m, off, off+int64(n))
								if e != nil || !bytes.Equal(p, b[off:off+int64(n)]) {
									t.Fatal("native exact", e)
								}
							}
							runtime.ReadMemStats(&z)
							t.Logf("ps=%d arm=%s size=%d rep=%d wall=%s alloc=%d logical=%d physical=%d optimize=%s", ps, arm, n, rep, time.Since(at), z.TotalAlloc-a.TotalAlloc, l, p, optimize)
						}
					}
				})
			}
		})
	}
}
