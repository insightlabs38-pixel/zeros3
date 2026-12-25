package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"syscall"
	"testing"
	"time"
)

func cp361CPU() time.Duration {
	var r syscall.Rusage
	if e := syscall.Getrusage(syscall.RUSAGE_SELF, &r); e != nil {
		panic(e)
	}
	return time.Duration(r.Utime.Nano() + r.Stime.Nano())
}
func cp361Plan(rep OptimizeReport) [32]byte {
	// Compare complete native current/planned layout price/model and content
	// transitions, excluding timing and cache counters.
	type action struct {
		SHA, From, To string
		Bases         []string
		Depth         int
	}
	var a []action
	for _, v := range rep.Changes {
		a = append(a, action{v.SHA, v.From, v.To, v.Bases, v.Depth})
	}
	sort.Slice(a, func(i, j int) bool { return a[i].SHA < a[j].SHA })
	b, e := json.Marshal(struct {
		Current, Planned OptimizeState
		Actions          []action
	}{rep.Current, rep.Planned, a})
	if e != nil {
		panic(e)
	}
	return sha256.Sum256(b)
}
func cp361Copy(src, dst string) (int, int64, error) {
	n := 0
	var size int64
	e := filepath.WalkDir(src, func(p string, d os.DirEntry, e error) error {
		if e != nil {
			return e
		}
		rel, e := filepath.Rel(src, p)
		if e != nil {
			return e
		}
		target := filepath.Join(dst, rel)
		if d.IsDir() {
			return os.MkdirAll(target, 0700)
		}
		if !d.Type().IsRegular() {
			return fmt.Errorf("unexpected private cache path")
		}
		b, e := os.ReadFile(p)
		if e != nil {
			return e
		}
		if e = os.WriteFile(target, b, 0600); e != nil {
			return e
		}
		got, e := os.ReadFile(target)
		if e != nil || !bytes.Equal(got, b) {
			return fmt.Errorf("exact copied analysis entry: %v", e)
		}
		n++
		size += int64(len(b))
		return nil
	})
	return n, size, e
}
func cp361Make(t *testing.T, dir, key string, body [][]byte, packed bool) {
	t.Helper()
	s, e := OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	for _, b := range body {
		if _, e = seal199Put(s, "b", key, b, "application/octet-stream", nil); e != nil {
			t.Fatal(e)
		}
	}
	if packed {
		if _, e = s.placeAuthorityArchive(t.Context(), 0, true, 0, 0, 0); e != nil {
			t.Fatal(e)
		}
	}
}
func cp361Verify(t *testing.T, s *Store, key string, body [][]byte) {
	t.Helper()
	h, cur, e := s.ListVersions("b", key)
	if e != nil || cur == nil || len(h) != len(body)-1 {
		t.Fatal("actual retained versions", e, len(h))
	}
	for i, p := range body {
		var id string
		var sum [32]byte
		if i < len(h) {
			id, sum = h[i].manifestUUID, h[i].manifestSHA256
		} else {
			id, sum = cur.manifestUUID, cur.manifestSHA256
		}
		m, _, e := s.readManifestSHA(id, sum)
		if e != nil {
			t.Fatal(e)
		}
		r := s.newManifestReaderAt(m)
		sh := sha256.New()
		n, e := io.Copy(sh, io.NewSectionReader(r, 0, int64(len(p))))
		r.close()
		want := sha256.Sum256(p)
		if e != nil || n != int64(len(p)) || !bytes.Equal(sh.Sum(nil), want[:]) {
			t.Fatal("exact all retained native bytes", e)
		}
	}
	v, e := s.Verify(true)
	if e != nil || !v.OK() {
		t.Fatal(e, v.Issues)
	}
}
func TestBacklogCachePort361(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_251_ROOT")
	read := func(p string, max int) []byte {
		b, e := os.ReadFile(filepath.Join(root, p))
		if e != nil {
			t.Fatal(e)
		}
		return b[:min(len(b), max)]
	}
	source := [][]byte{}
	for _, id := range []string{"f6020da0439d4ae0cfb017bd66b943afba88cefd", "410606201f1b97f87b007ecedd0cd6629031b185", "6a8f18084021014b79f5b379c56c77554baa746e"} {
		source = append(source, read("wholetrace47/corpus/"+id+".go.txt", 1<<20))
	}
	elf := [][]byte{}
	for _, id := range []string{"rg-14.1.1.elf", "rg-15.0.0.elf", "rg-15.1.0.elf"} {
		elf = append(elf, read("elf116-corpus/"+id, 1<<20))
	}
	for _, f := range []struct {
		name        string
		body, other [][]byte
	}{{"source", source, elf}, {"elf", elf, source}} {
		t.Run(f.name, func(t *testing.T) {
			// Owned isolated local stores only, no cross-tenant service or cache exposure.
			src := t.TempDir()
			cp361Make(t, src, "origin/family", f.body, true)
			s, e := OpenStore(src)
			if e != nil {
				t.Fatal(e)
			}
			pol := OptimizePolicy{AuthPolicy: AuthPolicy{Order: "newest", AllowDelta: true, AllowRep: true, MaxDepth: 3, Workers: 2}, Profile: "archive", FastReencode: true}
			cpu := cp361CPU()
			baseline, e := s.AuthorityOptimize(t.Context(), pol)
			if e != nil || baseline.Reuse == nil {
				t.Fatal("native source cache", e)
			}
			t.Logf("source_family=%s work=%d cpu=%s reuse=%+v", f.name, baseline.WorkBytes, cp361CPU()-cpu, *baseline.Reuse)
			cp361Verify(t, s, "origin/family", f.body)
			if e = s.Close(); e != nil {
				t.Fatal(e)
			}
			for _, scenario := range []string{"same-packed", "same-loose", "partial-loose", "disjoint"} {
				b := f.body
				packed := scenario == "same-packed" || scenario == "disjoint"
				if scenario == "partial-loose" {
					b = append(append([][]byte(nil), b[:2]...), f.other[2])
				}
				if scenario == "disjoint" {
					b = f.other
				}
				var plan [32]byte
				for _, copied := range []bool{false, true} {
					dir := t.TempDir()
					key := "target/changed-name"
					cp361Make(t, dir, key, b, packed)
					var files int
					var size int64
					if copied {
						files, size, e = cp361Copy(filepath.Join(src, rgPlanCacheDir), filepath.Join(dir, rgPlanCacheDir))
						if e != nil || files == 0 {
							t.Fatal("copy exact private plan files", e)
						}
					}
					dst, e := OpenStore(dir)
					if e != nil {
						t.Fatal(e)
					}
					cpu := cp361CPU()
					rep, e := dst.AuthorityOptimize(t.Context(), pol)
					cost := cp361CPU() - cpu
					if e != nil || rep.Reuse == nil {
						t.Fatal(e)
					}
					digest := cp361Plan(rep)
					if !copied {
						plan = digest
					} else if digest != plan {
						t.Fatal("exact target plan differs from cold", scenario, digest, plan)
					}
					cp361Verify(t, dst, key, b)
					// Native apply retains its normal re-encode and full identity checks.
					apply := pol
					apply.Apply = true
					rep2, e := dst.AuthorityOptimize(t.Context(), apply)
					if e != nil || rep2.Failed != 0 {
						t.Fatal("native apply", e, rep2.Failed)
					}
					if _, e = dst.placeAuthorityArchive(t.Context(), 0, true, 0, 0, 0); e != nil {
						t.Fatal(e)
					}
					if e = dst.Close(); e != nil {
						t.Fatal(e)
					}
					dst, e = OpenStore(dir)
					if e != nil {
						t.Fatal(e)
					}
					cp361Verify(t, dst, key, b)
					if e = dst.Close(); e != nil {
						t.Fatal(e)
					}
					t.Logf("family=%s scenario=%s copied=%v private_cache_files=%d private_cache_logical=%d actual_plan=%x native_work=%d cpu=%s reuse=%+v apply=%d", f.name, scenario, copied, files, size, digest, rep.WorkBytes, cost, *rep.Reuse, rep2.Applied)
				}
			}
		})
	}
}
