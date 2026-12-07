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

func TestLR241SignedCurlFrameHoldout(t *testing.T) {
	root := os.Getenv("LR241_INPUT")
	if root == "" {
		t.Fatal("set LR241_INPUT")
	}
	for _, row := range []struct{ family, root, a, b, ha, hb string }{
		{"curl", root, "curl-8.22.0.tar.gz", "curl-8.23.0.tar.gz", "d54dd598bf05927a726deb38df31c6a255ba83ff1de57c5d1464dac3ed8f44a1", "e3de77cfa6367083c776a26647fc9f633b538c06c3baa73d931a252ac8f72b49"},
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
				df0Log(t, "LR241", map[string]any{"family": row.family, "ordinal": z.id, "tokens": z.f.Header.NTokens, "output_B": (z.f.End+7)/8 - z.f.Start/8, "program_B": len(z.p), "median_replay_ns": z.times[3], "median_checked_ns": z.checks[3], "stock_estimate_ns": float64(z.f.Header.NTokens) * 40})
			}
		})
	}
}
