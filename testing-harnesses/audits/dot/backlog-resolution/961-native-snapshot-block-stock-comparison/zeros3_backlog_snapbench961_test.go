package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"testing"
	"time"
)

func cpu961() time.Duration {
	var r syscall.Rusage
	_ = syscall.Getrusage(syscall.RUSAGE_SELF, &r)
	return time.Duration(r.Utime.Nano() + r.Stime.Nano())
}
func TestBacklogSnapBench961(t *testing.T) {
	w := os.Getenv("ZEROS3_BACKLOG_961_ROOT")
	raw, e := os.ReadFile(filepath.Join(w, "wholetrace47/corpus/f6020da0439d4ae0cfb017bd66b943afba88cefd.go.txt"))
	if e != nil {
		t.Fatal(e)
	}
	dir := t.TempDir()
	s, e := OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	defer func() { s.Close() }()
	s.setRepMode(repModeOff)
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	if e = s.enableSnapshotPages(); e != nil {
		t.Fatal(e)
	}
	dense := os.Getenv("ZEROS3_961_DENSE") != ""
	keys := 4096
	if dense {
		keys = 512
	}
	key := func(i int) string { return fmt.Sprintf("family/%04d/item-%05d", i/128, i) }
	body := func(i, ep int) []byte { off := ((i%1024)*353 + ep*7919) % (len(raw) - 256); return raw[off : off+256] }
	versions := make([]int, keys)
	put := func(i, ep int) {
		b := body(i, ep)
		done := s.beginOp()
		ing, e := s.ingestStream(bytes.NewReader(b), true, ingestOptions{size: int64(len(b)), overlapFlush: true})
		if e == nil {
			_, e = s.commitIngested("b", key(i), ing, "application/octet-stream", nil, putCondition{})
		}
		done()
		if e != nil {
			t.Fatal(e)
		}
		versions[i] = ep
	}
	for i := range keys {
		put(i, 0)
	}
	snaps := 0
	targets := []int{0, 4, 12}
	if dense {
		targets = []int{0, 4}
	}
	for _, target := range targets {
		for snaps < target {
			if dense {
				for j := 0; j < keys; j++ {
					put(j, snaps+1)
				}
			} else {
				for j := 0; j < 64; j++ {
					put((j*127+snaps*59)%keys, snaps+1)
				}
			}
			entries, e := s.captureSnapshotEntries("b", "")
			if e != nil || len(entries) != keys {
				t.Fatal("snapshot", len(entries), e)
			}
			d := snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: newUUIDv7(), CreatedAt: time.Now().UTC(), SourceBucket: "b", Entries: entries}
			if e = s.publishSnapshot(d); e != nil {
				t.Fatal(e)
			}
			snaps++
		}
		if e = s.nsConsolidate(true); e != nil {
			t.Fatal(e)
		}
		for trial := 0; trial < 3; trial++ {
			if e = s.Close(); e != nil {
				t.Fatal(e)
			}
			runtime.GC()
			var ma, mb runtime.MemStats
			runtime.ReadMemStats(&ma)
			at, cp := time.Now(), cpu961()
			s, e = OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			openWall, openCPU := time.Since(at), cpu961()-cp
			if s.graph != nil {
				t.Fatal("expected new native graph")
			}
			runtime.ReadMemStats(&mb)
			openA := mb.TotalAlloc - ma.TotalAlloc
			var prevC map[[32]byte]int64
			var prevM map[[32]byte]bool
			for kind := 0; kind < 3; kind++ {
				runtime.GC()
				runtime.ReadMemStats(&ma)
				at, cp = time.Now(), cpu961()
				rr, rep := graph271Mark(t, s, kind != 2, false)
				elapsed, spent := time.Since(at), cpu961()-cp
				runtime.ReadMemStats(&mb)
				alloc := mb.TotalAlloc - ma.TotalAlloc
				if s.graph == nil {
					t.Fatal("graph not admitted", rep.GraphMark)
				}
				c, m := graph271Sets(rr)
				if kind == 0 {
					prevC, prevM = c, m
				} else if !maps.Equal(prevC, c) || !maps.Equal(prevM, m) {
					t.Fatal("native mark membership", target, kind)
				}
				g := s.graph
				t.Logf("bench961 dense=%t snapshots=%d trial=%d kind=%d mark=%q wall=%s cpu=%s alloc=%d openWall=%s openCPU=%s openAlloc=%d graphbytes=%d manifests=%d chunks=%d roots=%d snapshotroots=%d snapshotskept=%d", dense, target, trial, kind, rep.GraphMark, elapsed, spent, alloc, openWall, openCPU, openA, rep.GraphBytes, len(m), len(c), g.roots, g.sroots, rep.GraphSnapshotsKept)
			}
			// Full independently expanded native scan, no reuse proof substitution.
			full, e := s.reachabilityScan(false, nil)
			if e != nil || !full.OK() {
				t.Fatal("full scan", e, full.Issues)
			}
			c, m := graph271Sets(full)
			if !maps.Equal(c, prevC) || !maps.Equal(m, prevM) {
				t.Fatal("full independent roots")
			}
		}
		for i := 0; i < keys; i += 137 {
			ent, m, e := s.headServed("b", key(i))
			if e != nil {
				t.Fatal(e)
			}
			got, e := s.readServedRange(m, 0, ent.size)
			if e != nil || sha256.Sum256(got) != sha256.Sum256(body(i, versions[i])) {
				t.Fatal("original body", i, e)
			}
		}
		v, e := s.Verify(true)
		if e != nil || !v.OK() {
			t.Fatal("full deep", e, v.Issues)
		}
	}
}
