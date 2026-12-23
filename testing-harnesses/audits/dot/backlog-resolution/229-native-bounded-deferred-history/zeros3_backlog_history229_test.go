package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"hash"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"testing"
	"time"
)

type hist229Case struct {
	name              string
	keys, depth, tail int
}

var hist229Cases = []hist229Case{{"small", 256, 8, 2}, {"medium", 384, 64, 2}, {"deep", 128, 256, 4}}

func hist229Digest(h hash.Hash, b []byte) {
	var n [8]byte
	binary.LittleEndian.PutUint64(n[:], uint64(len(b)))
	h.Write(n[:])
	h.Write(b)
}
func hist229RowsDigest(rows []historyNamespaceObject) [32]byte {
	h := sha256.New()
	for _, r := range rows {
		v := r.entry
		for _, b := range [][]byte{[]byte(r.bucket), []byte(r.key), []byte(v.versionID), []byte(v.manifestUUID), v.manifestSHA256[:], []byte(v.etag), []byte(v.contentType), []byte(v.reason), []byte(v.archivedAt.UTC().Format(time.RFC3339Nano))} {
			hist229Digest(h, b)
		}
		var n [16]byte
		binary.LittleEndian.PutUint64(n[:8], v.seq)
		binary.LittleEndian.PutUint64(n[8:], uint64(v.size))
		h.Write(n[:])
	}
	return [32]byte(h.Sum(nil))
}
func TestBacklogHistory229Prepare(t *testing.T) {
	root := os.Getenv("ZEROS3_HIST229_FIXTURE")
	if root == "" {
		t.Skip("explicit owned fixture path required")
	}
	if e := os.MkdirAll(root, 0755); e != nil {
		t.Fatal(e)
	}
	for _, cfg := range hist229Cases {
		t.Run(cfg.name, func(t *testing.T) {
			dir := filepath.Join(root, cfg.name)
			if _, e := os.Stat(dir); !os.IsNotExist(e) {
				t.Fatal("fixture path must be new", dir, e)
			}
			s, e := OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			s.mu.Lock()
			s.ns.auto = false
			s.mu.Unlock()
			if e = s.CreateBucket("b"); e != nil {
				t.Fatal(e)
			}
			for k := 0; k < cfg.keys; k++ {
				key := fmt.Sprintf("stream/%05d", k)
				for j := 0; j <= cfg.depth; j++ {
					if _, e = seal199Put(s, "b", key, []byte(fmt.Sprintf("history %d/%d", k, j)), "application/octet-stream", nil); e != nil {
						t.Fatal(e)
					}
				}
			}
			if e = s.nsConsolidate(true); e != nil {
				t.Fatal(e)
			}
			cp := s.ns.pubEnd
			if cp <= 0 {
				t.Fatal("no durable checkpoint")
			}
			if e = s.Close(); e != nil {
				t.Fatal(e)
			}
			s, e = OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			s.mu.Lock()
			s.ns.auto = false
			s.mu.Unlock()
			if s.ns.pubEnd != cp {
				t.Fatal("wrong checkpoint")
			}
			for j := 0; j < cfg.tail; j++ {
				for k := 0; k < cfg.keys; k++ {
					key := fmt.Sprintf("stream/%05d", k)
					if _, e = seal199Put(s, "b", key, []byte(fmt.Sprintf("tail %d/%d", k, j)), "application/octet-stream", nil); e != nil {
						t.Fatal(e)
					}
				}
			}
			end, _ := s.journalEnd()
			rows, e := s.snapshotHistory()
			if e != nil || len(rows) != cfg.keys*(cfg.depth+cfg.tail) {
				t.Fatal(e, len(rows))
			}
			expected := hist229RowsDigest(rows)
			proof, e := s.Verify(true)
			if e != nil || !proof.OK() {
				t.Fatal(e, proof.Issues)
			}
			if e = s.Close(); e != nil {
				t.Fatal(e)
			}
			// Outside the store: independent oracle receipt and adopted checkpoint.
			if e = os.WriteFile(filepath.Join(root, cfg.name+".receipt"), []byte(fmt.Sprintf("%d %d %x\n", cp, end, expected)), 0600); e != nil {
				t.Fatal(e)
			}
			t.Logf("fixture=%s rows=%d cp=%d end=%d exact=%x", cfg.name, len(rows), cp, end, expected)
		})
	}
}
func hist229DeferredCount(s *Store) (int, int64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	v := reflect.ValueOf(&s.ns).Elem()
	d, b := v.FieldByName("deferredHist"), v.FieldByName("deferredHistBytes")
	if !d.IsValid() || !b.IsValid() {
		return 0, 0
	}
	return d.Len(), b.Int()
}
func TestBacklogHistory229Reopen(t *testing.T) {
	root := os.Getenv("ZEROS3_HIST229_FIXTURE")
	if root == "" {
		t.Fatal("owned fixture root required")
	}
	for _, cfg := range hist229Cases {
		t.Run(cfg.name, func(t *testing.T) {
			want, e := os.ReadFile(filepath.Join(root, cfg.name+".receipt"))
			if e != nil {
				t.Fatal(e)
			}
			var cp, end int64
			var hashText string
			if _, e = fmt.Sscan(string(want), &cp, &end, &hashText); e != nil {
				t.Fatal(e)
			}
			for rep := 0; rep < 3; rep++ {
				dst := filepath.Join(t.TempDir(), "copy")
				if e = os.CopyFS(dst, os.DirFS(filepath.Join(root, cfg.name))); e != nil {
					t.Fatal(e)
				}
				runtime.GC()
				var a, b, c, d runtime.MemStats
				runtime.ReadMemStats(&a)
				at := time.Now()
				s, e := OpenStore(dst)
				openWall := time.Since(at)
				runtime.ReadMemStats(&b)
				if e != nil {
					t.Fatal(e)
				}
				s.mu.Lock()
				s.ns.auto = false
				s.mu.Unlock()
				if s.ns.pubEnd != cp || s.CheckpointFallback() != nil {
					t.Fatal("checkpoint not adopted", s.ns.pubEnd, cp, s.CheckpointFallback())
				}
				actualEnd, _ := s.journalEnd()
				if end != actualEnd {
					t.Fatal("journal suffix changed", end, actualEnd)
				}
				count, charge := hist229DeferredCount(s)
				// Price first small fraction of keys read, then one actual wide view.
				at = time.Now()
				n := max(1, cfg.keys/10)
				for k := 0; k < n; k++ {
					key := fmt.Sprintf("stream/%05d", k)
					rows, _, e := s.ListVersions("b", key)
					if e != nil || len(rows) != cfg.depth+cfg.tail {
						t.Fatal(key, e, len(rows))
					}
				}
				pointWall := time.Since(at)
				runtime.ReadMemStats(&c)
				afterCount, _ := hist229DeferredCount(s)
				at = time.Now()
				rows, e := s.snapshotHistory()
				viewWall := time.Since(at)
				runtime.ReadMemStats(&d)
				if e != nil || len(rows) != cfg.keys*(cfg.depth+cfg.tail) || fmt.Sprintf("%x", hist229RowsDigest(rows)) != hashText {
					t.Fatal("exact history receipt", e, len(rows))
				}
				done, _ := hist229DeferredCount(s)
				if done != 0 {
					t.Fatal("view did not materialize", done)
				}
				t.Logf("fixture=%s rep=%d open=%s point10=%s full_view=%s total=%s open_alloc=%d point_alloc=%d view_alloc=%d deferred=%d deferred_charge=%d after_point=%d exact=%s", cfg.name, rep, openWall, pointWall, viewWall, openWall+pointWall+viewWall, b.TotalAlloc-a.TotalAlloc, c.TotalAlloc-b.TotalAlloc, d.TotalAlloc-c.TotalAlloc, count, charge, afterCount, hashText)
				for k := 0; k < cfg.keys; k += max(1, cfg.keys/16) {
					key := fmt.Sprintf("stream/%05d", k)
					_, m, e := s.headServed("b", key)
					if e != nil {
						t.Fatal(e)
					}
					data, e := s.readServedRange(m, 0, m.man.TotalLength)
					if e != nil || !bytes.Equal(data, []byte(fmt.Sprintf("tail %d/%d", k, cfg.tail-1))) {
						t.Fatal(key, e)
					}
				}
				if rep == 2 {
					// Existing mutation and generation publication after replay must remain exact.
					key := "stream/00000"
					if _, e = seal199Put(s, "b", key, []byte("foreground after replay"), "application/octet-stream", nil); e != nil {
						t.Fatal(e)
					}
					keep := 2
					pr, e := s.PlanHistoryPrune(historyPruneOptions{Bucket: "b", Key: key, KeepLast: &keep})
					if e != nil {
						t.Fatal(e)
					}
					if e = s.ApplyHistoryPrune(&pr); e != nil {
						t.Fatal(e)
					}
					if e = s.nsConsolidate(true); e != nil {
						t.Fatal(e)
					}
					proof, e := s.Verify(true)
					if e != nil || !proof.OK() {
						t.Fatal(e, proof.Issues)
					}
				}
				if e = s.Close(); e != nil {
					t.Fatal(e)
				}
				if rep == 2 {
					s, e = OpenStore(dst)
					if e != nil {
						t.Fatal(e)
					}
					rows, _, e := s.ListVersions("b", "stream/00000")
					if e != nil || len(rows) != 2 {
						t.Fatal(e, len(rows))
					}
					proof, e := s.Verify(true)
					if e != nil || !proof.OK() {
						t.Fatal(e, proof.Issues)
					}
					if e = s.Close(); e != nil {
						t.Fatal(e)
					}
				}
			}
		})
	}
}

// Separate retained-heap characterization; no GC is inserted in the timed
// startup/point/full-view benchmark. Fixtures are the same exact capture.
func TestBacklogHistory229LiveHeap(t *testing.T) {
	root := os.Getenv("ZEROS3_HIST229_FIXTURE")
	if root == "" {
		t.Fatal("owned fixture required")
	}
	for _, name := range []string{"medium", "deep"} {
		t.Run(name, func(t *testing.T) {
			dst := filepath.Join(t.TempDir(), "copy")
			if e := os.CopyFS(dst, os.DirFS(filepath.Join(root, name))); e != nil {
				t.Fatal(e)
			}
			runtime.GC()
			var a, b, c runtime.MemStats
			runtime.ReadMemStats(&a)
			s, e := OpenStore(dst)
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			s.mu.Lock()
			s.ns.auto = false
			s.mu.Unlock()
			runtime.GC()
			runtime.ReadMemStats(&b)
			n, charge := hist229DeferredCount(s)
			rows, e := s.snapshotHistory()
			if e != nil {
				t.Fatal(e)
			}
			if len(rows) == 0 {
				t.Fatal("no history")
			}
			rows = nil
			runtime.GC()
			runtime.ReadMemStats(&c)
			t.Logf("family=%s before=%d live_open=%d live_after_view=%d delta_open=%d delta_after_view=%d deferred=%d charge=%d", name, a.HeapAlloc, b.HeapAlloc, c.HeapAlloc, int64(b.HeapAlloc)-int64(a.HeapAlloc), int64(c.HeapAlloc)-int64(a.HeapAlloc), n, charge)
		})
	}
}
