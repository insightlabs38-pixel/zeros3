package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
)

var backlogZBG566 int
var backstageZBGCalls566 atomic.Int64

func cpu566() time.Duration {
	var r syscall.Rusage
	_ = syscall.Getrusage(syscall.RUSAGE_SELF, &r)
	return time.Duration(r.Utime.Nano() + r.Stime.Nano())
}
func TestBacklogZN7Background566(t *testing.T) {
	defer func() { backlogZBG566 = 0 }()
	src := os.Getenv("ZEROS3_BACKLOG_556_ROOT")
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	type obj struct {
		raw []byte
		sha [32]byte
		man manifestV1
	}
	var fs []obj
	for _, name := range []string{"base-subset.safetensors", "instruct-subset.safetensors"} {
		raw, e := os.ReadFile(filepath.Join(src, name))
		if e != nil {
			t.Fatal(e)
		}
		done := s.beginOp()
		ing, e := s.ingestStream(bytes.NewReader(raw), true, ingestOptions{size: int64(len(raw)), overlapFlush: true})
		if e == nil {
			_, e = s.commitIngested("b", "series", ing, "application/octet-stream", nil, putCondition{})
		}
		done()
		if e != nil {
			t.Fatal(e)
		}
		ent, e := s.lookupObject("b", "series")
		if e != nil {
			t.Fatal(e)
		}
		man, e := s.readVerifiedManifest(ent.manifestUUID, ent.manifestSHA256)
		if e != nil {
			t.Fatal(e)
		}
		fs = append(fs, obj{raw, sha256.Sum256(raw), man})
	}
	pol := OptimizePolicy{AuthPolicy: AuthPolicy{Apply: true, Order: "newest", Workers: 1, AllowDelta: true, AllowRep: true, MaxDepth: 3}, Profile: "archive", FastReencode: true, Locality: []int{32}}
	r, e := s.AuthorityOptimize(t.Context(), pol)
	if e != nil || r.Failed != 0 {
		t.Fatal(e, r.Failed)
	}
	if _, e = s.placeAuthorityArchive(t.Context(), 0, false, 0, archiveMinBenefit, 0); e != nil {
		t.Fatal(e)
	}
	count := 0
	for _, f := range fs {
		rec, e := s.authLoad(f.sha)
		if e != nil {
			t.Fatal(e)
		}
		if rec == nil || rec.Form != authFormDelta {
			continue
		}
		c := s.newAuthCtx()
		selected := authZN7IsContainer(c, rec)
		c.close()
		if !selected {
			continue
		}
		count++
		for _, pattern := range []string{"local-hot", "two-region", "sequential-small", "mixed-large-small"} {
			for rep := 0; rep < 3; rep++ {
				for a := 0; a < 3; a++ {
					arm := (a + rep) % 3
					backlogZBG566 = arm
					backstageZBGCalls566.Store(0)
					reader := s.newAuthObjAt(f.man)
					runtime.GC()
					var before, after runtime.MemStats
					runtime.ReadMemStats(&before)
					at, cpu := time.Now(), cpu566()
					for i := 0; i < 64; i++ {
						n := 4096
						var off int64
						switch pattern {
						case "local-hot":
							off = int64(32768 + (i%4)*4096)
						case "two-region":
							off = int64(32768 + (i%4)*4096)
							if i%2 == 1 {
								off += int64(len(f.raw)) / 2
							}
						case "sequential-small":
							off = int64(i * 4096)
						case "mixed-large-small":
							if i%4 == 0 {
								n = 256 << 10
								off = int64(i/4) * (256 << 10)
							} else {
								off = int64(i*7919) % (int64(len(f.raw)) - 4096)
							}
						}
						buf := make([]byte, n)
						got, e := reader.ReadAt(buf, off)
						if e != nil || got != len(buf) || !bytes.Equal(buf, f.raw[off:off+int64(n)]) {
							t.Fatal("exact actual native background read", pattern, arm, off, e)
						}
					}
					wall, spent := time.Since(at), cpu566()-cpu
					runtime.ReadMemStats(&after)
					reader.close()
					t.Logf("native_ZN7_background pattern=%s rep=%d arm=%d direct_calls=%d alloc=%d cpu=%s wall=%s", pattern, rep, arm, backstageZBGCalls566.Load(), after.TotalAlloc-before.TotalAlloc, spent, wall)
				}
			}
		}
	}
	backlogZBG566 = 0
	if count == 0 {
		t.Log("Actual native plan did not select ZN7; no path claim")
	}
	for i, f := range fs {
		if i == 1 {
			ent, m, e := s.headServed("b", "series")
			if e != nil || ent.size != int64(len(f.raw)) {
				t.Fatal(e)
			}
			got, e := s.readServedRange(m, 0, ent.size)
			if e != nil || !bytes.Equal(got, f.raw) {
				t.Fatal("exact current", e)
			}
		} else {
			hs, _, e := s.ListVersions("b", "series")
			if e != nil {
				t.Fatal(e)
			}
			found := false
			for _, h := range hs {
				m, e := s.servedManifest(h.manifestUUID, h.manifestSHA256)
				if e != nil {
					t.Fatal(e)
				}
				got, e := s.readServedRange(m, 0, m.man.TotalLength)
				if e != nil {
					t.Fatal(e)
				}
				if bytes.Equal(got, f.raw) {
					found = true
				}
			}
			if !found {
				t.Fatal(fmt.Sprintf("exact original history %x", f.sha))
			}
		}
	}
	v, e := s.Verify(true)
	if e != nil || !v.OK() {
		t.Fatal("native deep", e, v.Issues)
	}
}
