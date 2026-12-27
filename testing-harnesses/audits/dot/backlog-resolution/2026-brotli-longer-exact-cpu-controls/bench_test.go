package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"testing"
	"time"
)

func cpu2026() int64 {
	var r syscall.Rusage
	syscall.Getrusage(syscall.RUSAGE_SELF, &r)
	return (r.Utime.Sec+r.Stime.Sec)*1e9 + (r.Utime.Usec+r.Stime.Usec)*1000
}
func TestBacklogBrotliCPU2026(t *testing.T) {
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
		cpu := cpu2026()
		loops := 24
		if shape == "warm-q9" || shape == "low" {
			loops = 60
		}
		for i := 0; i < loops; i++ {
			for _, x := range xs {
				run(x)
			}
		}
		dt := cpu2026() - cpu
		wall := time.Since(now)
		runtime.ReadMemStats(&b)
		t.Logf("shape=%s streams=%d cpu_ns=%d wall_ns=%d alloc=%d", shape, loops*len(xs), dt, wall.Nanoseconds(), b.TotalAlloc-a.TotalAlloc)
	}
}
