package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"runtime/pprof"
	"testing"
)

func ma1643Dump(t *testing.T, file, profile string) {
	t.Helper()
	f, e := os.Create(file)
	mustOK(t, e)
	mustOK(t, pprof.Lookup(profile).WriteTo(f, 0))
	mustOK(t, f.Close())
}
func TestMA1643CheckpointOpenAttribution(t *testing.T) {
	if os.Getenv("MA1643_PROFILE_DIR") == "" {
		t.Skip("profile staging directory required")
	}
	out := os.Getenv("MA1643_PROFILE_DIR")
	dir := t.TempDir()
	s, e := OpenStore(dir)
	mustOK(t, e)
	mustOK(t, s.CreateBucket("b"))
	data := []byte("release object identity")
	for i := range 8192 {
		key := fmt.Sprintf("source/deep/shared-prefix/part-%08d", i)
		_, e = s.PutObject("b", key, data, "text/plain", nil)
		mustOK(t, e)
	}
	mustOK(t, s.nsConsolidate(true))
	mustOK(t, s.Close())
	for _, lane := range []string{"quiet", "suffix"} {
		if lane == "suffix" {
			s, e = OpenStore(dir)
			mustOK(t, e)
			for i := range 512 {
				key := fmt.Sprintf("source/deep/shared-prefix/part-%08d", i*13)
				_, e = s.PutObject("b", key, data, "text/plain", nil)
				mustOK(t, e)
			}
			mustOK(t, s.Close())
		}
		runtime.GC()
		ma1643Dump(t, filepath.Join(out, lane+"-before.pb"), "allocs")
		f, e := os.Create(filepath.Join(out, lane+"-cpu.pb"))
		mustOK(t, e)
		mustOK(t, pprof.StartCPUProfile(f))
		var a, b runtime.MemStats
		runtime.ReadMemStats(&a)
		for round := range 36 {
			s, e = openStore(dir, false, true)
			mustOK(t, e)
			if s.ns.gen == nil {
				t.Fatal("checkpoint not adopted", lane, round)
			}
			mustOK(t, s.Close())
		}
		runtime.ReadMemStats(&b)
		pprof.StopCPUProfile()
		mustOK(t, f.Close())
		runtime.GC()
		ma1643Dump(t, filepath.Join(out, lane+"-after.pb"), "allocs")
		s, e = OpenStore(dir)
		mustOK(t, e)
		_, raw, e := s.GetObject("b", "source/deep/shared-prefix/part-00008191")
		mustOK(t, e)
		if !bytes.Equal(raw, data) {
			t.Fatal("changed output")
		}
		mustOK(t, s.Close())
		t.Logf("MA1643 attribution lane=%s opens=36 alloc_each=%d count_each=%d", lane, (b.TotalAlloc-a.TotalAlloc)/36, (b.Mallocs-a.Mallocs)/36)
	}
}
