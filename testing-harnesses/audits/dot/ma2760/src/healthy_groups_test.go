package main

import (
	"os"
	"runtime"
	"testing"
	"time"
)

func TestMA2760HealthyGroups(t *testing.T) {
	if os.Getenv("MA2760_ARM") == "" {
		t.Skip("paired native fixture only")
	}
	b9Grouped(t, 1024)
	s, e := OpenStore(t.TempDir())
	mustOK(t, e)
	defer s.Close()
	mustOK(t, s.ensureFeature(agFeature))
	frames := make([][]byte, 1536)
	for i := range frames {
		ps := make([]authPiece, 8)
		for j := range ps {
			ps[j] = authPiece{SHA: ma2744Digest(600000 + i*9 + j), Len: 64}
		}
		rec := &authRecord{SHA: ma2744Digest(i), Size: int64(len(ps)) * 64, Gen: 1, Form: authFormPin, Pieces: ps}
		raw, e := rec.marshal()
		mustOK(t, e)
		frames[i] = agFrame(agRecordFrame, raw)
	}
	s.auth.pubMu.Lock()
	e = s.agAppend(frames, nil)
	s.auth.pubMu.Unlock()
	mustOK(t, e)
	frames = nil
	first, e := s.agCompact(false)
	mustOK(t, e)
	if first.Groups < 256 || first.Compacted != 0 || first.FramesCopied != 0 {
		t.Fatal("wrong healthy layout", first)
	}
	ma2760SelectNS.Store(0)
	runtime.GC()
	var a, b runtime.MemStats
	runtime.ReadMemStats(&a)
	cpu0, start := df72CPU(), time.Now()
	for i := 0; i < 32; i++ {
		r, e := s.agCompact(false)
		mustOK(t, e)
		if r != first {
			t.Fatal("healthy compaction report changed", r, first)
		}
	}
	wall, cpu := time.Since(start), df72CPU()-cpu0
	runtime.ReadMemStats(&b)
	t.Logf("MA2760 healthy groups=%d arm=%s pair=%s passes=32 elapsed_ns=%d cpu_ns=%d alloc=%d select_ns=%d",
		first.Groups, os.Getenv("MA2760_ARM"), os.Getenv("MA2760_PAIR"), wall.Nanoseconds(), cpu.Nanoseconds(), b.TotalAlloc-a.TotalAlloc, ma2760SelectNS.Load())
}
