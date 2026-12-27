package main

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"syscall"
	"testing"
	"time"
)

func cpu2095() int64 {
	var r syscall.Rusage
	syscall.Getrusage(syscall.RUSAGE_SELF, &r)
	return (r.Utime.Sec+r.Stime.Sec)*1e9 + (r.Utime.Usec+r.Stime.Usec)*1000
}
func TestBacklogCombinedArrayCheck2095(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	dir := "/tmp/zs-resume/studies/2095"
	b, e := os.ReadFile(filepath.Join(dir, "fixture.json"))
	must(e)
	var fixes struct {
		Owner, Weather map[string]struct {
			SHA256 string
			Size   int64
			Shape  []int64
		}
	}
	must(json.Unmarshal(b, &fixes))
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	var weather ArrayCommit
	for _, q := range []struct {
		name, path string
		oracle     map[string]struct {
			SHA256 string
			Size   int64
			Shape  []int64
		}
	}{
		{"owner", "/tmp/zs-resume/studies/2093/zarr", fixes.Owner}, {"weather", filepath.Join(dir, "weather"), fixes.Weather},
	} {
		t.Run(q.name, func(t *testing.T) {
			root, e := s.ArrayImportDir(context.Background(), q.path, "", "")
			must(e)
			if q.name == "weather" {
				weather = root
			}
			old, e := s.arrayCheck2095Stock(root.Tree, root.Generation, "", true, true)
			must(e)
			current, e := s.ArrayCheck(root.Tree, root.Generation, "", true)
			must(e)
			if !reflect.DeepEqual(old, current) || current.Damaged != 0 {
				t.Fatalf("exact full check %+v vs %+v", old, current)
			}
			if len(current.Arrays) != len(q.oracle) {
				t.Fatalf("array count %d/%d", len(current.Arrays), len(q.oracle))
			}
			for _, a := range current.Arrays {
				want, ok := q.oracle[a.Path]
				if !ok {
					t.Fatal("unexpected path", a.Path)
				}
				if a.Opaque == "" && a.Digest != want.SHA256 {
					t.Fatalf("NumPy digest %s %s/%s", a.Path, a.Digest, want.SHA256)
				}
				t.Logf("actual array %s files=%d units=%d physical-proof digest=%s", a.Path, a.Files, a.Units, a.Digest)
			}
			for _, flags := range [][2]bool{{false, true}, {true, false}} {
				a, e := s.arrayCheck(root.Tree, root.Generation, "", flags[0], flags[1])
				must(e)
				b, e := s.arrayCheck2095Stock(root.Tree, root.Generation, "", flags[0], flags[1])
				must(e)
				if !reflect.DeepEqual(a, b) {
					t.Fatal("ordinary noncombined semantics")
				}
			}
			for pair := 0; pair < 4; pair++ {
				for step := 0; step < 2; step++ {
					candidate := (pair+step)%2 == 1
					runtime.GC()
					var m, n runtime.MemStats
					runtime.ReadMemStats(&m)
					start, ct := time.Now(), cpu2095()
					var a *ArrayCheckResult
					if candidate {
						a, e = s.ArrayCheck(root.Tree, root.Generation, "", true)
					} else {
						a, e = s.arrayCheck2095Stock(root.Tree, root.Generation, "", true, true)
					}
					must(e)
					wall, cpu := time.Since(start), cpu2095()-ct
					runtime.ReadMemStats(&n)
					if !reflect.DeepEqual(a, old) {
						t.Fatal("repeat exact full check")
					}
					t.Logf("actual %s pair=%d candidate=%t cpu=%d wall=%d alloc=%d", q.name, pair, candidate, cpu, wall.Nanoseconds(), n.TotalAlloc-m.TotalAlloc)
				}
			}
		})
	}
	// Ordinary corrupt-content control in a private local tree generation:
	// both complete-check routes must reject digest publication on damage.
	w, e := s.FileTreeOpen(weather.Tree, weather.Generation)
	must(e)
	f, e := w.OpenFile("weather-plain/c/0/0/0", os.O_RDWR, 0644)
	must(e)
	n, e := f.WriteAt([]byte{0}, 0)
	must(e)
	if n != 1 {
		t.Fatal("short control write")
	}
	must(f.Close())
	r, e := w.Commit()
	must(e)
	must(w.Close())
	old, e := s.arrayCheck2095Stock(r.Tree, r.Gen, "", true, true)
	must(e)
	got, e := s.ArrayCheck(r.Tree, r.Gen, "", true)
	must(e)
	if !reflect.DeepEqual(old, got) || got.Damaged == 0 {
		t.Fatalf("complete structural damage reporting %+v/%+v", old, got)
	}
	for _, x := range got.Arrays {
		if x.Path == "weather-plain" && (x.Digest != "" || len(x.Problems) == 0) {
			t.Fatal("damaged data got logical digest")
		}
	}
	t.Logf("actual malformed local chunk exact full-check report, damage=%d", got.Damaged)
}
