package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"

	"math"
	"os"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"sync/atomic"
	"testing"
	"time"
)

func TestRecordImportSoftMemory5078(t *testing.T) {
	var rows []struct {
		Name   string
		Bytes  int
		SHA256 string
	}
	b, e := os.ReadFile(os.Getenv("ZS_SOURCE5075"))
	if e != nil {
		t.Fatal(e)
	}
	if e = json.Unmarshal(b, &rows); e != nil || len(rows) != 1501 {
		t.Fatal(e, len(rows))
	}
	src, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	root, e := src.RecordsCreate("genuine large transfer")
	must(e)
	var total int64
	for i := 0; i < len(rows); i += 128 {
		batch := RecordBatch{Expect: root.Gen}
		for _, x := range rows[i:min(i+128, len(rows))] {
			v, e := os.ReadFile(filepath.Join(os.Getenv("ZS_GO_ROOT"), "src", x.Name))
			must(e)
			h := sha256.Sum256(v)
			if len(v) != x.Bytes || hex.EncodeToString(h[:]) != x.SHA256 {
				t.Fatal("source pin", x.Name)
			}
			total += int64(len(v))
			batch.Ops = append(batch.Ops, RecordOp{Op: "put", Key: x.Name, Value: v})
		}
		r, e := src.RecordsCommit(root.ID, &batch)
		must(e)
		root = r.Root
	}
	if total != 50390059 {
		t.Fatal(total)
	}
	f, e := os.CreateTemp("", "rec-wire-5075-*.tmp")
	must(e)
	defer func() { f.Close(); os.Remove(f.Name()) }()
	stats, e := src.RecordsExport(f, root.ID, 0, root.Gen)
	must(e)
	want := root.commit
	must(src.Close())
	t.Logf("genuine sources=%d bytes=%d generations=%d wire=%d", len(rows), total, root.Gen, stats.Bytes)

	oldLimit := debug.SetMemoryLimit(-1)
	oldGC := debug.SetGCPercent(100)
	defer func() { debug.SetMemoryLimit(oldLimit); debug.SetGCPercent(oldGC) }()
	for _, limit := range []int64{math.MaxInt64, 64 << 20, 96 << 20} {
		for rep := 0; rep < 2; rep++ {
			for j := 0; j < 2; j++ {
				arm := (j + rep) % 2
				dir := t.TempDir()
				s, e := OpenStore(dir)
				must(e)
				_, e = f.Seek(0, 0)
				must(e)
				debug.SetMemoryLimit(limit)
				runtime.GC()
				var before, after runtime.MemStats
				runtime.ReadMemStats(&before)
				var peak atomic.Uint64
				peak.Store(before.HeapAlloc)
				done := make(chan struct{})
				joined := make(chan struct{})
				go func() {
					defer close(joined)
					ticker := time.NewTicker(10 * time.Millisecond)
					defer ticker.Stop()
					var mem runtime.MemStats
					for {
						select {
						case <-done:
							return
						case <-ticker.C:
							runtime.ReadMemStats(&mem)
							for old := peak.Load(); mem.HeapAlloc > old; old = peak.Load() {
								if peak.CompareAndSwap(old, mem.HeapAlloc) {
									break
								}
							}
						}
					}
				}()
				ts := time.Now()
				var r *RecordsImportResult
				var held, spool int64
				if arm == 0 {
					r, e = s.recordsImportSpool5075(f, false, nil, 0, func(v *recImport5075) { held = v.held.memBytes })
				} else {
					r, e = s.recordsImportSpool5075(f, false, nil, 32<<20, func(v *recImport5075) { held = v.held.memBytes; spool = v.held.spoolBytes })
				}
				elapsed := time.Since(ts)
				close(done)
				<-joined
				runtime.ReadMemStats(&after)
				debug.SetMemoryLimit(oldLimit)
				must(e)
				if r.Head.commit != want || r.Head.Gen != root.Gen {
					t.Fatal("root", limit, arm, r)
				}
				v, e := s.Verify(true)
				must(e)
				if !v.OK() {
					t.Fatal(v)
				}
				files, e := filepath.Glob(filepath.Join(s.root, "tmp", "rec-import-ref-*.tmp"))
				must(e)
				if len(files) != 0 {
					t.Fatal("spool cleanup")
				}
				t.Logf("soft_limit=%d rep=%d arm=%d held=%d spool=%d heap_before=%d sampled_peak=%d total_alloc=%d gc=%d pause_ms=%.3f wall_ms=%.3f exact=true", limit, rep, arm, held, spool, before.HeapAlloc, peak.Load(), after.TotalAlloc-before.TotalAlloc, after.NumGC-before.NumGC, float64(after.PauseTotalNs-before.PauseTotalNs)/1e6, float64(elapsed.Microseconds())/1000)
				must(s.Close())
				must(os.RemoveAll(dir))
			}
		}
	}
}
