package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"reflect"
	"runtime"
	"testing"
)

func TestMA4124Wire(t *testing.T) {
	for _, size := range []int{300 << 10, 2 << 20} {
		for _, shape := range []string{"relocated", "json"} {
			p, target := df25Reloc(uint64(size), size)
			if shape == "json" {
				_, p, target = df16History(4124, size)
			}
			bases := [][]byte{p}
			src := df16Srcs(bases)
			ops := df16Match(t, bases, target)
			sum := sha256.Sum256(target)
			for j := range 8 {
				opts := xdEncOpts{span: 64 << 10, program: 1024 << 10, resid: j&1 != 0, demote: j&4 != 0, dict: j&2 != 0, coding: j&2 != 0}
				old, or, oc, e := ma4124StockEncodeFramed(src, ops, target, sum, opts.span, opts.program, opts)
				mustOK(t, e)
				out, nr, nc, e := xdEncodeFramed(src, ops, target, sum, opts.span, opts.program, opts)
				mustOK(t, e)
				if !bytes.Equal(out, old) || !reflect.DeepEqual(or, nr) || !reflect.DeepEqual(oc, nc) {
					t.Fatalf("changed envelope geometry %s %d arm %d", shape, size, j)
				}
				got, e := df16EngineDecode(out, bases)
				mustOK(t, e)
				if !bytes.Equal(got, target) {
					t.Fatal("decoded body differs", shape, size, j)
				}
			}
		}
		t.Logf("MA4124 exact: %d-byte JSON and relocation frame proof", size)
	}
}

func TestMA4124SignedResidual(t *testing.T) {
	l := newAuthLab(t)
	base, target := df25Reloc(41, 1<<20)
	next := bytes.Clone(target)
	for i := 1000; i < len(next); i += 9973 {
		next[i] ^= 0x5a
	}
	l.put("v0", base)
	l.put("v1", target)
	l.put("v2", next)
	p := OptimizePolicy{AuthPolicy: AuthPolicy{Apply: true, Order: "oldest", MaxDepth: 2, MaxBases: 2, MinSaving: .05}, Profile: "archive"}
	p.noLZRCFrames = true
	p.noDemote = true
	rep, e := l.s.AuthorityOptimize(context.Background(), p)
	mustOK(t, e)
	if rep.Applied == 0 || rep.Failed != 0 || df25StoreVersions(t, l)[xdVersionResid] == 0 {
		t.Fatalf("native residual witness absent %+v", rep)
	}
	l.reclaim()
	l.close()
	l.open()
	l.verifyOK("reopened signed residual frames")
	signed := gf2SignedReader(t, l)
	for key, v := range l.want {
		if !bytes.Equal(signed(key, 0, 0), v) {
			t.Fatal("whole bytes differ", key)
		}
		for _, o := range []int{0, 4093, 65531, 65536, len(v) - 4096} {
			if !bytes.Equal(signed(key, o, 4096), v[o:o+4096]) {
				t.Fatal("range bytes differ", key, o)
			}
		}
	}
	t.Log("MA4124 exact: durable residual envelope and all signed ranges")
}

func TestMA4124DisabledTrial(t *testing.T) {
	const width = 300 << 10
	p, target := df25Reloc(4124, width)
	bases := [][]byte{p}
	src := df16Srcs(bases)
	ops := df16Match(t, bases, target)
	sum := sha256.Sum256(target)
	opts := xdEncOpts{span: 64 << 10, program: 1024 << 10, resid: true, demote: false, coding: true}
	for round := range 4 {
		var outputs [2][]byte
		var allocs [2]uint64
		for k := range 2 {
			arm := (round + k) & 1
			encode := xdEncodeFramed
			if arm == 0 {
				encode = ma4124StockEncodeFramed
			}
			var before, after runtime.MemStats
			runtime.ReadMemStats(&before)
			out, _, _, err := encode(src, ops, target, sum, opts.span, opts.program, opts)
			runtime.ReadMemStats(&after)
			mustOK(t, err)
			outputs[arm] = out
			allocs[arm] = after.TotalAlloc - before.TotalAlloc
		}
		if !bytes.Equal(outputs[0], outputs[1]) {
			t.Fatal("disabled demotion changed frame")
		}
		t.Logf("MA4124 isolated round=%d stock=%d candidate=%d", round, allocs[0], allocs[1])
	}
}
