package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"syscall"
	"testing"
	"time"
)

// Exact directed shared-byte coverage, native CDC identities and lengths.
func o447Overlap(base, target []chunkRef) (int64, int64) {
	src := make(map[string]int64)
	for _, c := range base {
		src[c.SHA256] = c.Length
	}
	seen := make(map[string]bool)
	var coverage, unique int64
	for _, c := range target {
		if src[c.SHA256] == c.Length {
			coverage += c.Length
			if !seen[c.SHA256] {
				unique += c.Length
				seen[c.SHA256] = true
			}
		}
	}
	return coverage, unique
}

// A bounded bottom-k union estimator, rather than treating two truncated
// samples as independent random sets.
func o447Sketch(a, b []uint64, k int) float64 {
	aa, bb := make(map[uint64]bool), make(map[uint64]bool)
	for _, v := range a {
		aa[v] = true
	}
	for _, v := range b {
		bb[v] = true
	}
	var all []uint64
	for v := range aa {
		all = append(all, v)
	}
	for v := range bb {
		if !aa[v] {
			all = append(all, v)
		}
	}
	slices.Sort(all)
	all = all[:min(k, len(all))]
	if len(all) == 0 {
		return 0
	}
	n := 0
	for _, v := range all {
		if aa[v] && bb[v] {
			n++
		}
	}
	return float64(n) / float64(len(all))
}
func TestBacklogOverlapCost447(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_251_ROOT")
	pairs := []struct{ family, a, b string }{
		{"Go-control", "wholetrace47/corpus/f6020da0439d4ae0cfb017bd66b943afba88cefd.go.txt", "wholetrace47/corpus/410606201f1b97f87b007ecedd0cd6629031b185.go.txt"},
		{"ELF-holdout", "elf116-corpus/rg-15.0.0.elf", "elf116-corpus/rg-15.1.0.elf"},
		{"DLL-holdout", "clr112-corpus/system.text.json-8.0.5.dll", "clr112-corpus/system.text.json-8.0.6.dll"},
		{"DEX-holdout", "dex111-corpus/kiss-228.dex", "dex111-corpus/kiss-229.dex"},
		{"DEX-unrelated", "dex111-corpus/calendar-25.dex", "dex111-corpus/loop-20302.dex"},
	}
	for _, p := range pairs {
		t.Run(p.family, func(t *testing.T) {
			a, e := os.ReadFile(filepath.Join(root, p.a))
			if e != nil {
				t.Fatal(e)
			}
			b, e := os.ReadFile(filepath.Join(root, p.b))
			if e != nil {
				t.Fatal(e)
			}
			// Use complete genuine artifacts, no synthetic subsampling.
			t.Logf("base=%s bytes=%d sha=%x target=%s bytes=%d sha=%x", p.a, len(a), sha256.Sum256(a), p.b, len(b), sha256.Sum256(b))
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
			var refs [2][]chunkRef
			for i, data := range [][]byte{a, b} {
				done := s.beginOp()
				ing, e := s.ingestStream(bytes.NewReader(data), true, ingestOptions{size: int64(len(data)), overlapFlush: true})
				if e == nil {
					refs[i] = ing.chunks
					_, e = s.commitIngested("b", []string{"release/00", "release/01"}[i], ing, "application/octet-stream", nil, putCondition{})
				}
				done()
				if e != nil {
					t.Fatal(e)
				}
			}
			for _, k := range []string{"release/00", "release/01"} {
				o, e := s.lookupObject("b", k)
				if e != nil {
					t.Fatal(e)
				}
				m, _, e := s.readManifestSHA(o.manifestUUID, o.manifestSHA256)
				if e != nil {
					t.Fatal(e)
				}
				i := int(k[len(k)-1] - '0')
				if !slices.Equal(refs[i], m.Chunks) {
					t.Fatal("actual native CDC mismatch")
				}
			}
			at := time.Now()
			cov, uni := o447Overlap(refs[0], refs[1])
			overlapTime := time.Since(at)
			at = time.Now()
			sim := o447Sketch(authFeatures(a, 128), authFeatures(b, 128), 128)
			sketchTime := time.Since(at)
			if _, e = s.placeAuthorityArchive(t.Context(), 0, false, 0, 0, 0); e != nil {
				t.Fatal(e)
			}
			beforeL, beforeP := o447Bytes(t, dir)
			before := o447Dir(t, dir)
			pol := OptimizePolicy{AuthPolicy: AuthPolicy{Apply: true, Order: "newest", AllowDelta: true, AllowRep: true, MaxDepth: 3, Workers: 2}, Profile: "archive", FastReencode: true}
			at = time.Now()
			r, e := s.AuthorityOptimize(t.Context(), pol)
			optTime := time.Since(at)
			if e != nil || r.Failed != 0 {
				t.Fatal(e, r.Failed)
			}
			if _, e = s.placeAuthorityArchive(t.Context(), 0, false, 0, 0, 0); e != nil {
				t.Fatal(e)
			}
			o447Check(t, s, "release/00", a)
			o447Check(t, s, "release/01", b)
			o447Deep(t, s)
			if e = s.Close(); e != nil {
				t.Fatal(e)
			}
			s, e = OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			o447Check(t, s, "release/00", a)
			o447Check(t, s, "release/01", b)
			o447Deep(t, s)
			afterL, afterP := o447Bytes(t, dir)
			after := o447Dir(t, dir)
			t.Logf("family=%s before_alloc=%v after_alloc=%v without_plan_cache=%d→%d", p.family, before, after, beforeP-before["plan-cache"], afterP-after["plan-cache"])
			t.Logf("family=%s base_rows=%d target_rows=%d coverage=%d unique=%d frac=%.6f sketch=%.6f overlap_time=%s sketch_time=%s opt_time=%s native_current=%d native_planned=%d diff=%d deltas=%d reps=%d applied=%d before_logical=%d after_logical=%d before_physical=%d after_physical=%d", p.family, len(refs[0]), len(refs[1]), cov, uni, float64(cov)/float64(len(b)), sim, overlapTime, sketchTime, optTime, r.Current.Bytes, r.Planned.Bytes, r.Current.Bytes-r.Planned.Bytes, r.Planned.Deltas, r.Planned.Reps, r.Applied, beforeL, afterL, beforeP, afterP)
		})
	}
}

func o447Dir(t *testing.T, root string) map[string]int64 {
	t.Helper()
	m := map[string]int64{}
	if e := filepath.WalkDir(root, func(p string, d fs.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if !d.Type().IsRegular() {
			return nil
		}
		rel, e := filepath.Rel(root, p)
		if e != nil {
			return e
		}
		first := rel
		for i, ch := range rel {
			if ch == filepath.Separator {
				first = rel[:i]
				break
			}
		}
		fi, e := d.Info()
		if e != nil {
			return e
		}
		m[first] += fi.Sys().(*syscall.Stat_t).Blocks * 512
		return nil
	}); e != nil {
		t.Fatal(fmt.Errorf("inventory: %w", e))
	}
	return m
}
