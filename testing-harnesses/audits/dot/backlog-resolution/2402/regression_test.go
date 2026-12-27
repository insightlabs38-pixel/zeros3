package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"reflect"
	"runtime"
	"slices"
	"testing"
	"time"
)

func TestBacklogDenseMatcherShape2402(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	raw, e := os.ReadFile("/tmp/zs-base235/zeros3.go")
	must(e)
	elf, e := os.ReadFile("/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin/go")
	must(e)
	if fmt.Sprintf("%x", sha256.Sum256(raw)) != "f590bad07f2f365197b3f6417bfb6ac20ada41cc40add27de6f8da1842484f69" || fmt.Sprintf("%x", sha256.Sum256(elf)) != "1db869c560a193573a71be466a34e0d4abb7792d78165c6102cdda069276a3a8" {
		t.Fatal("actual inputs")
	}
	changed := func(b []byte, step int) []byte {
		p := bytes.Clone(b)
		for i := step; i < len(p); i += step {
			p[i] ^= 1
		}
		return p
	}
	type input struct {
		name   string
		bases  [][]byte
		target []byte
	}
	fs := []input{
		{"source-near", [][]byte{raw[:1<<20]}, changed(raw[:1<<20], 4096)},
		{"source-rebase", [][]byte{raw[2<<20 : 3<<20]}, changed(raw[:1<<20], 4096)},
		{"elf-near", [][]byte{elf[:1<<20]}, changed(elf[:1<<20], 4096)},
		{"multi-cross", [][]byte{raw[:350000], elf[100000:450000], nil, raw[2<<20 : (2<<20)+350000]}, append(bytes.Clone(raw[2<<20:(2<<20)+210000]), elf[120000:340000]...)},
		{"unrelated", [][]byte{raw[:1<<20]}, elf[:1<<20]},
	}
	exact := func(ops []dwDcoreOp, bases [][]byte, target []byte) {
		var out []byte
		for _, op := range ops {
			if op.TPos != int64(len(out)) {
				t.Fatal("program positions")
			}
			if op.Base < 0 {
				out = append(out, op.Lit...)
			} else {
				out = append(out, bases[op.Base][op.Off:op.Off+op.N]...)
			}
		}
		if !bytes.Equal(out, target) {
			t.Fatal("native reconstructed bytes")
		}
	}
	for _, f := range fs {
		for _, loc := range []int{0, 32} {
			p := dwDcoreDefaultParams()
			x, e := dwDcoreBuildIndex(f.bases, p)
			must(e)
			stock := x.MatchLocal(f.target, loc)
			exact(stock, f.bases, f.target)
			var c probeCount2402
			got := x.MatchCount2402(f.target, loc, &c)
			if !reflect.DeepEqual(got, stock) {
				t.Fatal("count changed exact program", f.name, loc)
			}
			methods := []func([]byte, int) []dwDcoreOp{x.MatchLocal, x.MatchSpan2402, x.MatchDeferred2402}
			for i, m := range methods {
				got = m(f.target, loc)
				if !reflect.DeepEqual(got, stock) {
					t.Fatal("exact operation choice", f.name, loc, i)
				}
			}
			var samples [3][]int64
			for repeat := range 5 {
				for k := range 3 {
					a := (repeat + k) % 3
					runtime.GC()
					start := time.Now()
					var ops []dwDcoreOp
					for j := range 3 {
						ops = methods[a](f.target, loc)
						_ = j
					}
					samples[a] = append(samples[a], time.Since(start).Nanoseconds()/3)
					if !reflect.DeepEqual(ops, stock) {
						t.Fatal("timed exact")
					}
					runtime.KeepAlive(ops)
				}
			}
			var med [3]int64
			for i := range samples {
				slices.Sort(samples[i])
				med[i] = samples[i][2]
			}
			t.Logf("input=%s loc=%d target=%d anchors=%d table=%d dropped=%d ops=%d probes=%d empty=%d tags=%d cached=%d verified=%d median_ns=%v raw=%v", f.name, loc, len(f.target), x.Anchors, len(x.table), x.Dropped, len(stock), c.probes, c.empty, c.tags, c.cached, c.verified, med, samples)
		}
	}
	// Explicit wrap and over-table probe control using a genuine short source base,
	// with identical cache state and winner for every starting position.
	p := dwDcoreDefaultParams()
	p.MaxAnchors = 16
	p.MaxProbe = 64
	x, e := dwDcoreBuildIndex([][]byte{raw[:37]}, p)
	must(e)
	for i := 0; i+16 <= 37; i++ {
		for _, loc := range []int{0, 32} {
			h := x.hash0(raw[i:])
			a, b, c, d := x.bestNear(raw[:37], i, 0, h, -1, loc, nil)
			e, f, g, j := x.bestNearSpan2402(raw[:37], i, 0, h, -1, loc, nil)
			if a != e || b != f || c != g || d != j {
				t.Fatal("tiny wrap")
			}
		}
	}
	// Controlled full-table wrap; real legal virtual offset/tag, repeated probes.
	h := x.hash0(raw[:37])
	mixed := dwDcore_mix64(h)
	tag := (mixed >> 8) & 0xffffff
	y := *x
	y.table = make([]uint64, 16)
	y.tmask = 15
	y.tshift = 60
	y.p.MaxProbe = 64
	for i := range y.table {
		y.table[i] = (tag << dwDcore_posBits) | 1
	}
	for _, loc := range []int{0, 32} {
		a, b, c, d := y.bestNear(raw[:37], 0, 0, h, -1, loc, nil)
		e, f, g, j := y.bestNearSpan2402(raw[:37], 0, 0, h, -1, loc, nil)
		if a != e || b != f || c != g || d != j {
			t.Fatal("explicit repeated wrap")
		}
	}

}
