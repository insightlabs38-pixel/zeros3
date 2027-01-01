package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

type receipt5126 struct {
	plan                      [32]byte
	nodes, options            int
	readHit, readMiss, writes int
	cache, writeBytes, alloc  int64
	ms                        float64
	rows, used, kept, raw     int
}

func TestNativeReadCacheGenerationRetention5126(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	root := os.Getenv("ZS_ROOT5126")
	goRoot := os.Getenv("ZS_GO_ROOT")
	var inv []struct {
		Name   string
		Bytes  int
		SHA256 string
	}
	b, e := os.ReadFile(filepath.Join(root, "studies/5061/out/source.json"))
	must(e)
	must(json.Unmarshal(b, &inv))
	names := []string{"cmd/compile/internal/ssa/opGen.go", "cmd/compile/internal/ssa/rewrite386.go", "cmd/compile/internal/ssa/_gen/simdAMD64ops.go"}
	bodies := make([][]byte, len(names))
	for i, n := range names {
		for _, p := range inv {
			if p.Name == n {
				bodies[i], e = os.ReadFile(filepath.Join(goRoot, "src", n))
				must(e)
				h := sha256.Sum256(bodies[i])
				if len(bodies[i]) != p.Bytes || hex.EncodeToString(h[:]) != p.SHA256 {
					t.Fatal(n)
				}
				break
			}
		}
		if len(bodies[i]) == 0 {
			t.Fatal(n)
		}
	}
	// Three distinct real source-derived families, overlapping but nonidentical
	// 32 KiB windows. Same input sequence and exact content SHA for all arms.
	body := func(f, i int) []byte {
		p := bodies[f]
		off := (i * 317) % (len(p) - (32 << 10))
		return p[off : off+32<<10]
	}
	put := func(s *Store, f, i int) {
		key := fmt.Sprintf("%c/%03d", 'a'+f, i)
		_, e := s.PutObject("source-families", key, body(f, i), "text/plain", nil)
		must(e)
	}
	orig := t.TempDir()
	s, e := OpenStore(orig)
	must(e)
	must(s.CreateBucket("source-families"))
	for f := 0; f < 3; f++ {
		for i := 0; i < 12; i++ {
			put(s, f, i)
		}
	}
	must(s.Close())
	dirs := []string{t.TempDir(), t.TempDir(), t.TempDir()}
	for _, d := range dirs {
		must(os.CopyFS(d, os.DirFS(orig)))
	}
	t.Setenv("ZEROS3_PLAN_CACHE", "8")
	// Ensure every arm has the same model/executable identity. Alternative
	// retention changes only which exact already-known rows get serialized.
	pol := OptimizePolicy{AuthPolicy: AuthPolicy{AllowDelta: true, MaxDepth: 2, MaxBases: 2, Candidates: 4, MinObject: 4096, Workers: 1}, Profile: "mixed", Algorithm: "global"}
	phases := []struct {
		scope                         string
		addFamily, addStart, addCount int
	}{
		{"", -1, 0, 0}, {"a/", 0, 12, 4}, {"b/", 1, 12, 4}, {"a/", -1, 0, 0}, {"c/", 2, 12, 4}, {"b/", -1, 0, 0}, {"", 0, 16, 4}, {"a/", -1, 0, 0},
	}
	defer func() { auditRMode5126 = 0; auditRReceipt5126 = nil }()
	totalRows, totalHits := 0, 0
	for phase, p := range phases {
		var results [3]receipt5126
		for off := 0; off < 3; off++ {
			arm := (off + phase) % 3
			s, e := OpenStore(dirs[arm])
			must(e)
			if p.addFamily >= 0 {
				for i := p.addStart; i < p.addStart+p.addCount; i++ {
					put(s, p.addFamily, i)
				}
			}
			q := pol
			if p.scope != "" {
				q.Bucket = "source-families"
				q.Prefix = p.scope
			}
			// Force normal plan work after reopen; no applied representation and no
			// synthetic R records. Test-only mode selects retention at actual save.
			auditRMode5126 = arm
			var rec receipt5126
			auditRReceipt5126 = func(rows, used, kept, raw int) { rec.rows = rows; rec.used = used; rec.kept = kept; rec.raw = raw }
			runtime.GC()
			var ma, mb runtime.MemStats
			runtime.ReadMemStats(&ma)
			start := time.Now()
			r, e := s.AuthorityOptimize(context.Background(), q)
			must(e)
			rec.ms = float64(time.Since(start).Microseconds()) / 1000
			runtime.ReadMemStats(&mb)
			rec.alloc = int64(mb.TotalAlloc - ma.TotalAlloc)
			// Complete native semantic receipt; ignore elapsed time/cache counters.
			x, e := json.Marshal([]any{r.Model, r.Planned, r.Changes})
			must(e)
			rec.plan = sha256.Sum256(x)
			rec.nodes, rec.options = r.Nodes, r.Options
			if r.Reuse == nil {
				t.Fatal("plan cache not active")
			}
			rec.readHit, rec.readMiss, rec.writes = r.Reuse.ReadHits, r.Reuse.ReadMisses, r.Reuse.Written
			rec.cache, rec.writeBytes = r.Reuse.Bytes, r.Reuse.WrittenBytes
			if r.Applied != 0 || r.Failed != 0 {
				t.Fatal("unexpected mutation", r.Applied, r.Failed)
			}
			auditRReceipt5126 = nil
			must(s.Close())
			results[arm] = rec
			totalRows += rec.rows
			totalHits += rec.readHit
			t.Logf("phase=%d scope=%q arm=%d nodes=%d options=%d hits=%d misses=%d R_save_rows=%d used=%d kept=%d raw=%d full_cache_bytes=%d cache_written_bytes=%d files_written=%d alloc=%d elapsed_ms=%.3f plan=%x", phase, p.scope, arm, rec.nodes, rec.options, rec.readHit, rec.readMiss, rec.rows, rec.used, rec.kept, rec.raw, rec.cache, rec.writeBytes, rec.writes, rec.alloc, rec.ms, rec.plan)
		}
		for arm := 1; arm < 3; arm++ {
			if results[arm].plan != results[0].plan || results[arm].nodes != results[0].nodes || results[arm].options != results[0].options {
				t.Fatal("plan differs despite disposable cache retention", phase, arm, results[0].plan, results[arm].plan)
			}
		}
	}
	for _, d := range dirs {
		s, e := OpenStore(d)
		must(e)
		v, e := s.Verify(true)
		must(e)
		if !v.OK() {
			t.Fatal(v)
		}
		must(s.Close())
	}
	// Ensure the reference actually generated nontrivial cache entries.
	if totalRows == 0 || totalHits == 0 {
		t.Fatal("no actual persistent R rows/hits", totalRows, totalHits)
	}
}
