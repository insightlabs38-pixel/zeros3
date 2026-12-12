package main

import (
	"bytes"
	"crypto/sha256"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"
)

func TestMA2082FrameLiveHeapPressure(t *testing.T) {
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
	defer ma2080Mode.Store(false)
	for rep := range 3 {
		for arm := range 2 {
			flag := (rep+arm)%2 != 0
			ma2080Mode.Store(flag)
			func() {
				var a, b runtime.MemStats
				d := &authDeltaBody{c: &authCtx{}, hdr: h, frames: map[int]xdLocalFrame{}}
				runtime.GC()
				runtime.GC()
				runtime.ReadMemStats(&a)
				for i, f := range h.frames {
					var charge int64
					op, e := xdDecodeFrameCharged(&h, i, blob[f.poff:f.poff+f.plen], nil, &charge)
					if e != nil || len(op) == 0 {
						t.Fatal("valid frame decode", e)
					}
					d.retainFrame(i, op, charge)
				}
				runtime.GC()
				runtime.GC()
				runtime.ReadMemStats(&b)
				live := int64(b.HeapAlloc) - int64(a.HeapAlloc)
				t.Logf("MA2082 row rep=%d charged=%t recorded=%d frames=%d heap_delta=%d allocated=%d", rep, flag, d.held, len(d.frames), live, b.TotalAlloc-a.TotalAlloc)
				if flag && (d.held > authServedFrameBytes || len(d.frames) >= len(h.frames)) {
					t.Fatal("must respect accounting under pressure", d.held, len(d.frames))
				}
				if !flag && len(d.frames) != len(h.frames) {
					t.Fatal("stock control no longer holds all frames")
				}
				runtime.KeepAlive(d)
				runtime.KeepAlive(restored)
				runtime.KeepAlive(all)
				runtime.KeepAlive(blob)
			}()
		}
	}
}
