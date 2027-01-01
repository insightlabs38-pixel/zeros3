package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func TestRecordImportSpool5075(t *testing.T) {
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
	for _, arm := range []struct {
		mode      string
		threshold int64
	}{{"stock", -1}, {"reference-memory", 0}, {"reference-spool-8MiB", 8 << 20}, {"reference-spool-32MiB", 32 << 20}} {
		s, e := OpenStore(t.TempDir())
		must(e)
		_, e = f.Seek(0, 0)
		must(e)
		runtime.GC()
		var before, after, mid runtime.MemStats
		runtime.ReadMemStats(&before)
		start := time.Now()
		var r *RecordsImportResult
		var mem, spool int64
		var entries int
		if arm.threshold < 0 {
			r, e = s.RecordsImport(f, false)
		} else {
			r, e = s.recordsImportSpool5075(f, false, nil, arm.threshold, func(v *recImport5075) {
				runtime.GC()
				runtime.ReadMemStats(&mid)
				mem, spool = v.held.memBytes, v.held.spoolBytes
				entries = len(v.held.mem) + len(v.held.ix)
				runtime.KeepAlive(v)
			})
		}
		elapsed := time.Since(start)
		runtime.ReadMemStats(&after)
		must(e)
		if r.Head.commit != want || r.Head.Gen != root.Gen {
			t.Fatal("root", arm.mode, r)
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
		t.Logf("mode=%s logical_payload_retained=%d spool_bytes=%d descriptors=%d heap_before=%d heap_proof_boundary=%d total_alloc=%d wall_including_gc_ms=%.3f exact=true", arm.mode, mem, spool, entries, before.HeapAlloc, mid.HeapAlloc, after.TotalAlloc-before.TotalAlloc, float64(elapsed.Microseconds())/1000)
		must(s.Close())
	}
	// Same actual stream with a different final digest byte: no root published,
	// no staging temp leakage, even after the spool crossed its threshold.
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	_, e = f.Seek(stats.Bytes-1, 0)
	must(e)
	one := make([]byte, 1)
	_, e = io.ReadFull(f, one)
	must(e)
	one[0] ^= 1
	_, e = f.Seek(0, 0)
	must(e)
	_, e = s.recordsImportSpool5075(io.MultiReader(io.LimitReader(f, stats.Bytes-1), bytes.NewReader(one)), false, nil, 8<<20, nil)
	if e == nil {
		t.Fatal("bad complete wire digest accepted")
	}
	roots, e := s.Records()
	must(e)
	if len(roots) != 0 {
		t.Fatal("published failed import")
	}
	files, e := filepath.Glob(filepath.Join(s.root, "tmp", "rec-import-ref-*.tmp"))
	must(e)
	if len(files) != 0 {
		t.Fatal("failed spool cleanup")
	}
}
