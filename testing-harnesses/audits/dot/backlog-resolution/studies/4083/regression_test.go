package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"runtime"
	"testing"
)

type retained4083 struct {
	MaxLive, MaxStale, MaxCombined, StaleSum int64
	Events                                   int
	RootStale                                []int64
	RootHeap                                 []uint64
}

func TestBacklogNativeGitFrameRetention4083(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	var rec struct {
		PackSHA   string
		PackBytes int64
		Objects   []struct {
			ID, SHA, Base string
			Bytes         int64
			Depth         int
			Offset        int64
		}
	}
	b, e := os.ReadFile("/tmp/zs-resume/studies/4083/out/manifest.json")
	must(e)
	must(json.Unmarshal(b, &rec))
	pack, e := os.ReadFile(os.Getenv("ZS4083_PACK"))
	must(e)
	if int64(len(pack)) != rec.PackBytes || fmt.Sprintf("%x", sha256.Sum256(pack)) != rec.PackSHA || len(rec.Objects) != 48 {
		t.Fatal("source pack")
	}
	verify := func(p *repGTPack) {
		t.Helper()
		if len(p.Entries) != len(rec.Objects) {
			t.Fatal("entry count")
		}
		for i, q := range rec.Objects {
			v := p.Entries[i]
			if fmt.Sprintf("%x", v.ID) != q.ID || v.Depth != q.Depth || v.RSize != q.Bytes {
				t.Fatalf("native entry %d vs git verify-pack", i)
			}
			if q.Base != "" && fmt.Sprintf("%x", p.Entries[v.Base].ID) != q.Base {
				t.Fatal("base", i)
			}
		}
	}
	parse := func() *repGTPack {
		p, e := repGTParsePackAt(bytes.NewReader(pack), int64(len(pack)), repGTSHA1, repGTDefaultLimits())
		must(e)
		return p
	}
	p := parse()
	expected, e := p.Resolve()
	must(e)
	verify(p)
	p = nil
	runtime.GC()
	for rep := 0; rep < 3; rep++ {
		for _, clear := range []bool{rep%2 == 1, rep%2 == 0} {
			runtime.GC()
			var before runtime.MemStats
			runtime.ReadMemStats(&before)
			p := parse()
			var rt retained4083
			seen := 0
			st, e := p.auditResolve4083(clear, &rt, func(i int, v []byte) {
				if fmt.Sprintf("%x", sha256.Sum256(v)) != rec.Objects[i].SHA {
					t.Fatal("exact object SHA", i)
				}
				seen++
			})
			must(e)
			verify(p)
			if st != expected || seen != len(rec.Objects) || rt.MaxLive == 0 || rt.Events == 0 || clear && rt.MaxStale != 0 {
				t.Fatal("retention/equality", st, rt)
			}
			t.Logf("rep=%d clear=%v events=%d maxLive=%d maxStale=%d maxCombined=%d staleSum=%d rootStale=%v beforeHeap=%d rootHeap=%v", rep, clear, rt.Events, rt.MaxLive, rt.MaxStale, rt.MaxCombined, rt.StaleSum, rt.RootStale, before.HeapAlloc, rt.RootHeap)
		}
		runtime.GC()
	}
}
