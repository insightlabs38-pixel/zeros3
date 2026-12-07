package main

import (
	"crypto/sha256"
	"fmt"
	"math/rand"
	"os"
	"slices"
	"testing"
	"time"
)

func TestLR240CompiledFrameReplayCalibration(t *testing.T) {
	root, zroot := os.Getenv("LR222_INPUT"), os.Getenv("LR236_INPUT")
	if root == "" || zroot == "" {
		t.Fatal("set LR222_INPUT and LR236_INPUT")
	}
	for _, row := range []struct{ family, root, a, b, ha, hb string }{
		{"lua", root, "lua-5.4.8.tar.gz", "lua-5.4.9.tar.gz", "4f18ddae154e793e46eeab727c59ef1c0c0c2b744e7b94219710d76f530629ae", "2335b6c582a52654f94612bf10d2f4672805d05329aa6568b1d8cd9e5c6fb8e6"},
		{"nginx", root, "nginx-1.28.2.tar.gz", "nginx-1.28.3.tar.gz", "20e5e0f2c917acfb51120eec2fba9a4ba4e1e10fd28465067cc87a7d81a829a3", "2c96a946bfb0882a21744ed429770a2123ae1828c7c48665092993ddee91a918"},
		{"zlib", zroot, "zlib-1.3.2.tar.gz", "zlib-1.4.tar.gz", "bb329a0a2cd0274d05519d61c667c062e06990d72e125ee2dfa8de64f0119d16", "02dd159783677a749c04adbdd02b55b8a2bcc7e054f51b76b549199a916ad584"},
	} {
		t.Run(row.family, func(t *testing.T) {
			b, v := lr222Read(t, row.root, row.a, row.ha), lr222Read(t, row.root, row.b, row.hb)
			x := lr232Compile(t, b, v, lr232Fixed(len(b), 32<<10))
			type obs struct {
				f             translateFrame
				p             []byte
				id            int
				times, checks []int64
			}
			var f []obs
			for i := 0; i < x.plan.frameCount(); i++ {
				a := x.plan.frameAt(i)
				if a.Raw {
					continue
				}
				p, e := x.get(a.Program)
				mustOK(t, e)
				f = append(f, obs{f: a, p: p, id: i})
			}
			if len(f) == 0 {
				t.Fatal("no coded frames")
			}
			load := func(off, n int) ([]byte, error) {
				a := x.plan.baseOffset + off
				if a < 0 || n < 1 || a > len(b) || n > len(b)-a {
					return nil, fmt.Errorf("unexpected model range")
				}
				return b[a : a+n], nil
			}
			r := rand.New(rand.NewSource(240))
			for run := 0; run < 8; run++ {
				for _, i := range r.Perm(len(f)) {
					z := &f[i]
					start := time.Now()
					out, e := translateReplayFrameMode(z.p, z.f, x.plan.index.SourceTables, load, x.plan.mode)
					end := time.Now()
					mustOK(t, e)
					sum := sha256.Sum256(out)
					close := time.Now()
					if sum != z.f.Sum {
						t.Fatal("replay hash differs", z.id)
					}
					if run > 0 {
						z.times = append(z.times, end.Sub(start).Nanoseconds())
						z.checks = append(z.checks, close.Sub(start).Nanoseconds())
					}
				}
			}
			for _, z := range f {
				slices.Sort(z.times)
				slices.Sort(z.checks)
				df0Log(t, "LR240", map[string]any{"family": row.family, "ordinal": z.id, "tokens": z.f.Header.NTokens, "output_B": (z.f.End+7)/8 - z.f.Start/8, "program_B": len(z.p), "median_replay_ns": z.times[3], "median_checked_ns": z.checks[3], "stock_estimate_ns": float64(z.f.Header.NTokens) * 40})
			}
		})
	}
}
