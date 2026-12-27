package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"syscall"
	"testing"
	"time"
)

func cpu2005() int64 {
	var r syscall.Rusage
	syscall.Getrusage(syscall.RUSAGE_SELF, &r)
	return (r.Utime.Sec+r.Stime.Sec)*1e9 + (r.Utime.Usec+r.Stime.Usec)*1000
}
func TestBacklogBrotliCPU2005(t *testing.T) {
	if e := hcBrotliEnsureDict(); e != nil {
		t.Fatal(e)
	}
	dir := "/tmp/zs-resume/studies/1868"
	raw, e := os.ReadFile(filepath.Join(dir, "manifest.json"))
	if e != nil {
		t.Fatal(e)
	}
	var m struct {
		Rows []struct {
			Name, File, RawSHA, PackedSHA string
			Quality, LgWin, Raw, Packed   int
		}
	}
	if e = json.Unmarshal(raw, &m); e != nil {
		t.Fatal(e)
	}
	type f struct {
		name         string
		q, win       int
		body, packed []byte
	}
	var fs []f
	for _, r := range m.Rows {
		b, e := os.ReadFile(filepath.Join(dir, "data", r.Name+".raw"))
		if e != nil {
			t.Fatal(e)
		}
		p, e := os.ReadFile(filepath.Join(dir, "data", r.File))
		if e != nil {
			t.Fatal(e)
		}
		if fmt.Sprintf("%x", sha256.Sum256(b)) != r.RawSHA || fmt.Sprintf("%x", sha256.Sum256(p)) != r.PackedSHA {
			t.Fatal("fixture identity")
		}
		fs = append(fs, f{r.Name, r.Quality, r.LgWin, b, p})
	}
	run := func(x f) {
		var sink hcBrotliz3_sliceWriter
		p := hcBrotliz3Params{Quality: x.q, LgWin: x.win, SizeHint: uint32(len(x.body))}
		st, e := hcBrotliz3NewStream(p, &sink)
		if e != nil {
			t.Fatal(e)
		}
		if e = st.Write(hcBrotliz3OpFinish, x.body); e != nil {
			t.Fatal(e)
		}
		st.Close()
		if !bytes.Equal(sink.b, x.packed) {
			t.Fatalf("external exact %s q%d", x.name, x.q)
		}
	}
	for _, shape := range []string{"wide", "warm-q9", "mixed", "low"} {
		var xs []f
		for _, x := range fs {
			match := shape == "wide" && len(x.body) > 65536 || shape == "warm-q9" && len(x.body) <= 65536 && x.q == 9 || shape == "mixed" && len(x.body) <= 65536 || shape == "low" && x.q == 5
			if match {
				xs = append(xs, x)
			}
		}
		if len(xs) == 0 {
			t.Fatal("empty control")
		}
		runtime.GC()
		for _, x := range xs {
			run(x)
		}
		var a, b runtime.MemStats
		runtime.ReadMemStats(&a)
		now := time.Now()
		cpu := cpu2005()
		for i := 0; i < 6; i++ {
			for _, x := range xs {
				run(x)
			}
		}
		dt := cpu2005() - cpu
		wall := time.Since(now)
		runtime.ReadMemStats(&b)
		t.Logf("shape=%s streams=%d cpu_ns=%d wall_ns=%d alloc=%d", shape, 6*len(xs), dt, wall.Nanoseconds(), b.TotalAlloc-a.TotalAlloc)
	}
}

func TestBacklogTerminalBrotli2005(t *testing.T) {
	if err := hcBrotliEnsureDict(); err != nil {
		t.Fatal(err)
	}
	dir := "/tmp/zs-resume/studies/1868"
	raw, err := os.ReadFile(filepath.Join(dir, "manifest.json"))
	if err != nil {
		t.Fatal(err)
	}
	var m struct {
		Rows []struct {
			Name, File, RawSHA, PackedSHA string
			Quality, LgWin, Raw, Packed   int
		}
	}
	if err = json.Unmarshal(raw, &m); err != nil {
		t.Fatal(err)
	}
	if len(m.Rows) != 18 {
		t.Fatal("actual fixture coverage")
	}
	var wg sync.WaitGroup
	var accepted int
	sem := make(chan struct{}, 6)
	for _, r := range m.Rows {
		b, err := os.ReadFile(filepath.Join(dir, "data", r.Name+".raw"))
		if err != nil {
			t.Fatal(err)
		}
		p, err := os.ReadFile(filepath.Join(dir, "data", r.File))
		if err != nil {
			t.Fatal(err)
		}
		if fmt.Sprintf("%x", sha256.Sum256(b)) != r.RawSHA || fmt.Sprintf("%x", sha256.Sum256(p)) != r.PackedSHA {
			t.Fatal("fixture SHA")
		}
		// Repeated concurrent independent complete streams exercise recycled counters and sparse row reuse.
		for j := 0; j < 3; j++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				sem <- struct{}{}
				defer func() { <-sem }()
				var sink hcBrotliz3_sliceWriter
				st, e := hcBrotliz3NewStream(hcBrotliz3Params{Quality: r.Quality, LgWin: r.LgWin, SizeHint: uint32(len(b))}, &sink)
				if e != nil {
					t.Error(e)
					return
				}
				defer st.Close()
				if e = st.Write(hcBrotliz3OpFinish, b); e != nil || !bytes.Equal(sink.b, p) {
					t.Errorf("external exact %s q%d %v", r.Name, r.Quality, e)
					return
				}
				if r.Quality >= 8 && len(b) <= 65536 && st.e.h != nil {
					t.Errorf("eligible stream retained dense table %s q%d", r.Name, r.Quality)
				}
			}()
		}
		if !(r.Name == "source32" && r.Quality == 8 || r.Name == "tar32" && r.Quality == 9 || r.Name == "repeat32" && r.Quality == 9) {
			continue
		}
		out, tr, e := hcBrotliz3DecodeTrace(p, len(b))
		if e != nil || !bytes.Equal(out, b) {
			t.Fatal("native trace", e)
		}
		rec, ok := hcBrotliz3Derive(p, out, tr, 5)
		if !ok {
			t.Fatal("native producer derive")
		}
		q, e := rec.Replay(out)
		if e != nil || !bytes.Equal(q, p) {
			t.Fatal("native exact producer recipe", e)
		}
		accepted++
	}
	wg.Wait()
	if accepted != 3 {
		t.Fatal("derive control coverage", accepted)
	}
	// Sparse pool retention is bounded independent of previous streams.
	h := hcBrotliz3_newTerminalHasher(9, 22, 65536, 65535, false, hcBrotliz3_theDict.Load())
	for k := uint32(0); k < 2000; k++ {
		h.setSlot(k, 255, k, h.row(k))
	}
	z := h.sparse
	if z.retained <= len(z.small) {
		t.Fatal("retention control")
	}
	h.releaseTerminal()
	if z.retained != 0 || z.grown != nil {
		t.Fatal("oversized retained sparse overflow")
	}
}
