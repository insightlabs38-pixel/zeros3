package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"
	"time"
)

func TestBacklogCatalog547Dense(t *testing.T) {
	b, e := os.ReadFile(filepath.Join(os.Getenv("ZEROS3_BACKLOG_251_ROOT"), "elf116-corpus/zstd-1.5.6.tar.gz"))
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
	var original string
	for i := 0; i < 64; i++ {
		k := fmt.Sprintf("rep/%03d", i)
		done := s.beginOp()
		ing, e := s.ingestStream(bytes.NewReader(b), true, ingestOptions{size: int64(len(b)), overlapFlush: true})
		if e == nil {
			_, e = s.commitIngested("b", k, ing, "application/octet-stream", nil, putCondition{})
		}
		done()
		if e != nil {
			t.Fatal(e)
		}
		ent, e := s.lookupObject("b", k)
		if e != nil {
			t.Fatal(e)
		}
		m, e := s.readVerifiedManifest(ent.manifestUUID, ent.manifestSHA256)
		if e != nil {
			t.Fatal(e)
		}
		if i == 0 {
			if e = s.repBuild(m); e != nil {
				t.Fatal(e)
			}
			original = m.ManifestUUID
		} else if !s.repCloneRoot(original, m) {
			t.Fatal("valid clone", i)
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
	expected, e := s.repRootFiles()
	if e != nil || len(expected) != 64 {
		t.Fatal("dense actual root inventory", len(expected), e)
	}
	for rep := 0; rep < 6; rep++ {
		for _, filtered := range []bool{rep%2 == 0, rep%2 != 0} {
			runtime.GC()
			var a, z runtime.MemStats
			runtime.ReadMemStats(&a)
			at := time.Now()
			var live map[string]bool
			var f []string
			if filtered {
				live, f, e = s.repLiveRootFiles(s.repRootFiles)
			} else {
				live, e = s.liveManifestUUIDs()
				if e == nil {
					f, e = s.repRootFiles()
				}
			}
			elapsed := time.Since(at)
			runtime.ReadMemStats(&z)
			if e != nil || !slices.Equal(expected, f) {
				t.Fatal(e, "same inventory")
			}
			for _, u := range f {
				if !live[u] {
					t.Fatal("expected dense member")
				}
			}
			t.Logf("dense_actual_roots=%d filtered=%v rep=%d alloc=%d malloc=%d wall=%s", len(f), filtered, rep, z.TotalAlloc-a.TotalAlloc, z.Mallocs-a.Mallocs, elapsed)
		}
	}
	s.repEnsure()
	if !s.rep.built.Load() {
		t.Fatal("actual native catalog")
	}
	for i := 0; i < 64; i++ {
		ent, m, e := s.headServed("b", fmt.Sprintf("rep/%03d", i))
		if e != nil || ent.size != int64(len(b)) {
			t.Fatal(e)
		}
		got, e := s.readServedRange(m, 0, ent.size)
		if e != nil || !bytes.Equal(got, b) {
			t.Fatal("full actual original", i, e)
		}
	}
	v, e := s.Verify(true)
	if e != nil || !v.OK() {
		t.Fatal("native deep", e, v.Issues)
	}
}
