package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"
)

func elf287Size(dir string) (logical, alloc int64, err error) {
	err = filepath.WalkDir(dir, func(p string, d fs.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if d.IsDir() {
			return nil
		}
		fi, e := d.Info()
		if e != nil {
			return e
		}
		if fi.Mode().IsRegular() {
			logical += fi.Size()
			if x, ok := fi.Sys().(*syscall.Stat_t); ok {
				alloc += x.Blocks * 512
			}
		}
		return nil
	})
	return
}
func TestBacklogELF287PriceCalibration(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_251_ROOT")
	names := []string{"f6020da0439d4ae0cfb017bd66b943afba88cefd", "410606201f1b97f87b007ecedd0cd6629031b185", "6a8f18084021014b79f5b379c56c77554baa746e"}
	for _, norm := range []bool{false, true} {
		t.Run(fmt.Sprint(norm), func(t *testing.T) {
			dir := t.TempDir()
			s, e := OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			defer func() { s.Close() }()
			if e = s.CreateBucket("b"); e != nil {
				t.Fatal(e)
			}
			for i, n := range names {
				b, e := os.ReadFile(filepath.Join(root, "exe71", n, "zeros3"))
				if e != nil {
					t.Fatal(e)
				}
				if _, e = seal199Put(s, "b", fmt.Sprintf("version/%d", i), b, "application/octet-stream", nil); e != nil {
					t.Fatal(e)
				}
				t.Logf("norm=%t version=%d size=%d sha=%x", norm, i, len(b), sha256.Sum256(b))
			}
			before, physical, e := elf287Size(dir)
			if e != nil {
				t.Fatal(e)
			}
			pol := OptimizePolicy{AuthPolicy: AuthPolicy{Apply: true, Order: "oldest", AllowDelta: true, AllowRep: norm, MaxDepth: 2, MaxBases: 1, Candidates: 2, Workers: 2, MinSaving: .01, ReserveFreeBytes: 256 << 20}, Profile: "archive", Algorithm: "global", Canonical: norm, Executables: norm}
			at := time.Now()
			r, e := s.AuthorityOptimize(t.Context(), pol)
			if e != nil {
				t.Fatal(e)
			}
			receipt, e := json.Marshal(struct {
				Planned, Current OptimizeState
				Canon            *CanonStats
				Changes          []OptimizeChange
				Applied, Failed  int
			}{r.Planned, r.Current, r.Canon, r.Changes, r.Applied, r.Failed})
			if e != nil {
				t.Fatal(e)
			}
			t.Logf("norm=%t planning_elapsed=%s receipt=%s", norm, time.Since(at), receipt)
			if r.Failed != 0 {
				t.Fatal("native optimize apply failure", r.Failed)
			}
			if norm && (r.Canon == nil || r.Canon.Streams == 0) {
				t.Fatal("native normalization not exercised")
			}
			at = time.Now()
			_, e = s.placeAuthorityArchive(t.Context(), 0, false, 0, 0, 0)
			if e != nil {
				t.Fatal(e)
			}
			if e = s.Close(); e != nil {
				t.Fatal(e)
			}
			after, allocated, e := elf287Size(dir)
			if e != nil {
				t.Fatal(e)
			}
			s, e = OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			packs, recs, packBytes := s.packTotals()
			for i, n := range names {
				want, e := os.ReadFile(filepath.Join(root, "exe71", n, "zeros3"))
				if e != nil {
					t.Fatal(e)
				}
				obj, m, e := s.headServed("b", fmt.Sprintf("version/%d", i))
				if e != nil || obj.size != int64(len(want)) {
					t.Fatal("native root", i, e)
				}
				r := s.openBodyReaderFor(m, byteRange{0, int64(len(want)) - 1}, false)
				h := sha256.New()
				var total int64
				for {
					b, e := r.next()
					if e == io.EOF {
						break
					}
					if e != nil {
						r.close()
						t.Fatal(e)
					}
					h.Write(b)
					total += int64(len(b))
				}
				r.close()
				wantSHA := sha256.Sum256(want)
				if total != int64(len(want)) || !bytes.Equal(h.Sum(nil), wantSHA[:]) {
					t.Fatal("exact full executable", i, total)
				}
			}
			v, e := s.Verify(true)
			if e != nil || !v.OK() {
				t.Fatal(e, v.Issues)
			}
			// Whole-store allocation includes manifests, journal, pack/index metadata;
			// packBytes excludes general metadata. Keep distinct from planner scope.
			t.Logf("norm=%t settled_wall=%s planned_bytes=%d planned_component=%d planned_meta=%d actual_pack_bytes=%d packs=%d records=%d total_logical=%d->%d total_alloc=%d->%d", norm, time.Since(at), r.Planned.Bytes, r.Planned.ComponentBytes, r.Planned.MetaBytes, packBytes, packs, recs, before, after, physical, allocated)
		})
	}
}
