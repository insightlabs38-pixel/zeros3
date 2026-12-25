package main

import (
	"bytes"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"
	"time"
)

func TestBacklogCatalog547(t *testing.T) {
	for _, n := range []int{16, 8192} {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			root := os.Getenv("ZEROS3_BACKLOG_251_ROOT")
			raw, e := os.ReadFile(filepath.Join(root, "elf116-corpus/rg-15.1.0.elf"))
			if e != nil {
				t.Fatal(e)
			}
			dir := t.TempDir()
			s, e := OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			if e = s.CreateBucket("b"); e != nil {
				t.Fatal(e)
			}
			put := func(k string, b []byte) {
				done := s.beginOp()
				ing, e := s.ingestStream(bytes.NewReader(b), true, ingestOptions{size: int64(len(b)), overlapFlush: true})
				if e == nil {
					_, e = s.commitIngested("b", k, ing, "application/octet-stream", nil, putCondition{})
				}
				done()
				if e != nil {
					t.Fatal(e)
				}
			}
			for i := 0; i < n; i++ {
				a := (i * 7919) % (len(raw) - 1024)
				put(fmt.Sprintf("conventional/%05d", i), raw[a:a+1024])
			}
			// Reuse actual native gzip representations, only a few roots amidst a
			// real large namespace. No fake root entries or malformed test inputs.
			var original [][]byte
			for i, p := range []string{"elf116-corpus/ripgrep-15.0.0-x86_64-unknown-linux-musl.tar.gz", "elf116-corpus/zstd-1.5.6.tar.gz"} {
				b, e := os.ReadFile(filepath.Join(root, p))
				if e != nil {
					t.Fatal(e)
				}
				original = append(original, b)
				key := fmt.Sprintf("rep/%d", i)
				put(key, b)
				ent, e := s.lookupObject("b", key)
				if e != nil {
					t.Fatal(e)
				}
				man, e := s.readVerifiedManifest(ent.manifestUUID, ent.manifestSHA256)
				if e != nil {
					t.Fatal(e)
				}
				if e = s.repBuild(man); e != nil {
					t.Fatal("actual native representation build", e)
				}
			}
			if e = s.Close(); e != nil {
				t.Fatal(e)
			}
			s, e = OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			files, e := s.repRootFiles()
			if e != nil || len(files) < 2 {
				t.Fatal("actual root inventory", e, len(files))
			}
			interest := map[string]bool{}
			for _, u := range files {
				interest[u] = true
			}
			var oracle map[string]bool
			for rep := 0; rep < 4; rep++ {
				for _, filtered := range []bool{rep%2 == 1, rep%2 == 0} {
					runtime.GC()
					var before, after runtime.MemStats
					runtime.ReadMemStats(&before)
					at := time.Now()
					var live map[string]bool
					if filtered {
						var f []string
						live, f, e = s.repLiveRootFiles(s.repRootFiles)
						if !slices.Equal(f, files) {
							t.Fatal("same representation inventory")
						}
					} else {
						live, e = s.liveManifestUUIDs()
						if e == nil {
							f, e := s.repRootFiles()
							if e != nil || !slices.Equal(f, files) {
								t.Fatal("reference file list", e)
							}
						}
					}
					if e != nil {
						t.Fatal(e)
					}
					elapsed := time.Since(at)
					runtime.ReadMemStats(&after)
					found := map[string]bool{}
					for u := range interest {
						if live[u] {
							found[u] = true
						}
					}
					if len(found) != len(files) {
						t.Fatal("missing actual live rep root", len(found))
					}
					if oracle == nil {
						oracle = found
					} else if !maps.Equal(oracle, found) {
						t.Fatal("identical intersection")
					}
					t.Logf("rep=%d filtered=%v conventional=%d actual_rep_roots=%d live_map_entries=%d exact_intersection=%d alloc=%d malloc=%d wall=%s", rep, filtered, n, len(files), len(live), len(found), after.TotalAlloc-before.TotalAlloc, after.Mallocs-before.Mallocs, elapsed)
				}
			}
			s.repEnsure()
			if !s.rep.built.Load() {
				t.Fatal("native own catalog did not rebuild")
			}
			for i, b := range original {
				ent, m, e := s.headServed("b", fmt.Sprintf("rep/%d", i))
				if e != nil || ent.size != int64(len(b)) {
					t.Fatal(e)
				}
				got, e := s.readServedRange(m, 0, ent.size)
				if e != nil || !bytes.Equal(got, b) {
					t.Fatal("complete actual rep source", e)
				}
			}
			for i := 0; i < n; i++ {
				a := (i * 7919) % (len(raw) - 1024)
				ent, m, e := s.headServed("b", fmt.Sprintf("conventional/%05d", i))
				if e != nil || ent.size != 1024 {
					t.Fatal(e)
				}
				got, e := s.readServedRange(m, 0, 1024)
				if e != nil || !bytes.Equal(got, raw[a:a+1024]) {
					t.Fatal("complete original conventional object", i, e)
				}
			}
			v, e := s.Verify(true)
			if e != nil || !v.OK() {
				t.Fatal("native deep", e, v.Issues)
			}
		})
	}
}
