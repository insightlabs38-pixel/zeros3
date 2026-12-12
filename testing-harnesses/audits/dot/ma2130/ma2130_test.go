//go:build linux

package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"syscall"
	"testing"
	"time"
)

func ma2130CPU(t *testing.T) int64 {
	var r syscall.Rusage
	if e := syscall.Getrusage(syscall.RUSAGE_SELF, &r); e != nil {
		t.Fatal(e)
	}
	return r.Stime.Nano() + r.Utime.Nano()
}
func TestMA2130NativeGroupedAuthorityLoads(t *testing.T) {
	defer ma2130Mode.Store(0)
	files, e := filepath.Glob(filepath.Join(os.Getenv("LR631_CORPUS"), "nginx-*.tar.gz"))
	if e != nil || len(files) != 4 {
		t.Fatal("public pinned corpus")
	}
	contents := lr651Tar(t, files[3])
	var names []string
	for name, b := range contents {
		if len(b) >= 64<<10 {
			names = append(names, name)
		}
	}
	slices.Sort(names)
	if len(names) == 0 {
		t.Fatal("source fixtures")
	}
	seed := contents[names[0]]
	l := newAuthLab(t)
	mustOK(t, l.s.ensureFeature(agFeature))
	pin, e := g1Pin(l.s, seed[:8704])
	if e != nil {
		t.Fatal(e)
	}
	base := slices.Clone(seed[:256])
	baseSHA, e := g1Pin(l.s, base)
	if e != nil {
		t.Fatal(e)
	}
	var cases [][32]byte
	cases = append(cases, pin)
	for _, width := range []int{2, 32} {
		dst := append(bytes.Clone(base), seed[256:32768]...)
		if width == 32 {
			dst = append(dst, seed[32768:65536]...)
		}
		sha := sha256.Sum256(dst)
		ops := []xdOp{{base: 0, tpos: 0, n: 256}, {base: -1, tpos: 256, n: int64(len(dst) - 256), lit: dst[256:]}}
		wire, refs, e := xdEncodeOpsPol(df16Srcs([][]byte{base}), ops, dst, sha, xdEncOpts{span: 16 << 10, coding: true})
		if e != nil || len(refs) != 1 || refs[0].SHA != baseSHA {
			t.Fatal("valid native delta", e)
		}
		got, e := df16EngineDecode(wire, [][]byte{base})
		if e != nil || !bytes.Equal(got, dst) {
			t.Fatal("actual reconstructed bytes", e)
		}
		l.put(fmt.Sprint(width), dst)
		r := &authRecord{SHA: sha, Size: int64(len(dst)), Gen: 1, Form: authFormDelta, Depth: 1, Bases: refs, Sketch: make([]uint64, 16)}
		for i := range r.Sketch {
			r.Sketch[i] = uint64(i*37 + 5)
		}
		for i := 0; i < width; i++ {
			part := wire[i*len(wire)/width : (i+1)*len(wire)/width]
			h, e := l.s.casWrite(part)
			if e != nil || len(part) == 0 {
				t.Fatal("normal CAS piece", e)
			}
			r.Pieces = append(r.Pieces, authPiece{h, int64(len(part))})
		}
		if e := l.s.authPublish(r); e != nil {
			t.Fatal(e)
		}
		cases = append(cases, sha)
	}
	l.verifyOK("real valid grouped authority records")
	l.close()
	l.open()
	var want [][]byte
	for _, k := range cases {
		rt, e := l.s.authLoad(k)
		if e != nil || rt == nil {
			t.Fatal(e)
		}
		b, e := rt.marshal()
		if e != nil {
			t.Fatal(e)
		}
		want = append(want, b)
	}
	for i, sha := range cases {
		loc, known, e := l.s.agLookup(sha)
		if e != nil || !known || loc.kind != agRecordFrame || (loc.n <= 1024) != (i < 2) {
			t.Fatal("grouped shape", i, loc, e)
		}
		for trial := 0; trial < 7; trial++ {
			for arm := 0; arm < 4; arm++ {
				mode := int32((trial + arm) % 4)
				ma2130Mode.Store(mode)
				runtime.GC()
				var a, b runtime.MemStats
				runtime.ReadMemStats(&a)
				begin, cpu0 := time.Now(), ma2130CPU(t)
				var kept *authRecord
				for n := 0; n < 1024; n++ {
					v, e := l.s.authLoad(sha)
					if e != nil || v == nil || v.SHA != sha {
						t.Fatal("exact group lookup", e)
					}
					if n == 0 {
						kept = v
					}
				}
				elapsed, cpu := time.Since(begin).Nanoseconds(), ma2130CPU(t)-cpu0
				runtime.ReadMemStats(&b)
				// A subsequent different-record read may reuse the caller's stack;
				// the saved view still owns every parsed field.
				if _, e := l.s.authLoad(cases[(i+1)%len(cases)]); e != nil {
					t.Fatal(e)
				}
				value, e := kept.marshal()
				if e != nil || !bytes.Equal(value, want[i]) {
					t.Fatal("record changed under cross-read reuse", e)
				}
				t.Logf("MA2130 row case=%d frame=%d rep=%d mode=%d loads=1024 alloc=%d cpu=%d wall=%d", i, loc.n, trial, mode, b.TotalAlloc-a.TotalAlloc, cpu, elapsed)
			}
		}
	}
}
