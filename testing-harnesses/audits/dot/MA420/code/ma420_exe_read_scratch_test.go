package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"math/rand/v2"
	"os"
	"runtime"
	"slices"
	"testing"
	"time"
)

func TestMA420ExeReadScratch(t *testing.T) {
	path := os.Getenv("MA420_TOOL_BINARY")
	if path == "" {
		var e error
		path, e = os.Executable()
		if e != nil {
			t.Fatal(e)
		}
	}
	raw, e := os.ReadFile(path)
	if e != nil {
		t.Fatal(e)
	}
	l := newAuthLab(t)
	l.put("code.bin", raw)
	root, canon, e := l.s.repConstructCanon(l.man("code.bin"), nil, 0, nil, true)
	if e != nil {
		t.Fatal(e)
	}
	defer canon.close()
	env := &repEnv{Src: l.s.newRepSource(root.Descs, nil), Limits: repProdLimits, Body: func(s [32]byte, n int64) (io.ReaderAt, error) {
		if s != canon.SHA || n != canon.Size {
			return nil, errRepMissing
		}
		return canon.File, nil
	}}
	native, e := env.open(root.Rep)
	if e != nil {
		t.Fatal(e)
	}
	tables, _, e := exeLoad(native)
	if e != nil {
		t.Fatal(e)
	}
	var edges []int64
	for _, r := range tables.regions {
		if r.size > 0 {
			edges = append(edges, r.off, r.off+r.size-1)
		}
	}
	if len(edges) == 0 {
		t.Fatal("no recognized regions")
	}
	rng := rand.New(rand.NewPCG(420, 20))
	want := sha256.Sum256(raw)
	for i, v := range []bool{false, true, true, false, false, true} {
		run := ma420Original
		if v {
			run = exeReadRange
		}
		var before, after runtime.MemStats
		h := sha256.New()
		runtime.ReadMemStats(&before)
		start := time.Now()
		if e := run(native, 0, int64(len(raw)), h); e != nil {
			t.Fatal(e)
		}
		elapsed := time.Since(start)
		runtime.ReadMemStats(&after)
		if !slices.Equal(h.Sum(nil), want[:]) {
			t.Fatal("whole replay changed", v)
		}
		t.Logf("MA420 bytes %d regions %d reused %t trial %d whole_alloc_B %d elapsed_us %d", len(raw), len(tables.regions), v, i, after.TotalAlloc-before.TotalAlloc, elapsed.Microseconds())
		for j := range 30 {
			a := int64(rng.IntN(len(raw)))
			if j < len(edges) {
				a = edges[j]
			}
			n := min(int64(1+rng.IntN(80<<10)), int64(len(raw))-a)
			var buf bytes.Buffer
			e := run(native, a, n, &buf)
			if e != nil || !bytes.Equal(buf.Bytes(), raw[a:a+n]) {
				t.Fatal(fmt.Sprintf("range %d+%d %t", a, n, v), e)
			}
		}
	}
}
