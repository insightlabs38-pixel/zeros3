package main

import (
	"bytes"
	"crypto/sha256"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"
	"time"
)

func TestMA2099NativePieceCutBookkeeping(t *testing.T) {
	paths, e := filepath.Glob(filepath.Join(os.Getenv("LR631_CORPUS"), "curl-*.tar.gz"))
	if e != nil || len(paths) != 4 {
		t.Fatal("release corpus required")
	}
	files := lr651Tar(t, paths[3])
	var names []string
	for k, data := range files {
		if len(data) >= 64<<10 {
			names = append(names, k)
		}
	}
	slices.Sort(names)
	if len(names) == 0 {
		t.Fatal("need native text fixture")
	}
	sample := files[names[0]]
	const nFrame, litN, copyN = 512, 32 << 10, 256
	src := [][]byte{slices.Clone(sample[:copyN])}
	all := make([]byte, 0, nFrame*(litN+copyN))
	var ops []xdOp
	for i := range nFrame {
		ops = append(ops, xdOp{base: 0, tpos: int64(len(all)), n: copyN})
		all = append(all, src[0]...)
		lit := slices.Clone(sample[(i%2)*litN : (i%2+1)*litN])
		lit[0] ^= byte(i)
		ops = append(ops, xdOp{base: -1, tpos: int64(len(all)), n: litN, lit: lit})
		all = append(all, lit...)
	}
	options := xdEncOpts{span: litN + copyN, coding: true}
	blob, refs, e := xdEncodeOpsPol(df16Srcs(src), ops, all, sha256.Sum256(all), options)
	if e != nil || len(refs) != 1 {
		t.Fatal("valid one-base test", e)
	}
	restored, e := df16EngineDecode(blob, src)
	if e != nil || !bytes.Equal(restored, all) {
		t.Fatal("exact full native restore", e)
	}
	h, more, e := xdParseHeader(blob)
	if e != nil || more || len(h.frames) != nFrame {
		t.Fatal("complete framed envelope required", len(h.frames), e)
	}
	defer ma2099Mode.Store(0)
	short, _, e := xdEncodeOpsPol(df16Srcs(src), ops[:2], all[:(litN+copyN)], sha256.Sum256(all[:(litN+copyN)]), options)
	if e != nil {
		t.Fatal(e)
	}
	for _, z := range []struct {
		name string
		b    []byte
	}{{"wide-envelope", blob}, {"single-frame", short}, {"normal-raw", sample}, {"empty", nil}} {
		mode := []int64{0, 1, 2, 3}
		ma2099Mode.Store(0)
		want := authPieceEnds(z.b)
		for _, m := range mode {
			ma2099Mode.Store(m)
			if got := authPieceEnds(z.b); !slices.Equal(got, want) {
				t.Fatal("piece topology changed", z.name, m)
			}
		}
		if z.name == "empty" {
			continue
		}
		n := 128
		if z.name != "wide-envelope" {
			n = 4096
		}
		for rep := range 7 {
			for i := range mode {
				m := mode[(rep+i)%len(mode)]
				ma2099Mode.Store(m)
				var a, b runtime.MemStats
				runtime.ReadMemStats(&a)
				started := time.Now()
				for range n {
					ma2099Ends = authPieceEnds(z.b)
				}
				wall := time.Since(started).Nanoseconds()
				runtime.ReadMemStats(&b)
				t.Logf("MA2099 row case=%s rep=%d mode=%d pieces=%d iters=%d wall=%d alloc=%d", z.name, rep, m, len(want), n, wall, b.TotalAlloc-a.TotalAlloc)
			}
		}
	}
}

var ma2099Ends []int
