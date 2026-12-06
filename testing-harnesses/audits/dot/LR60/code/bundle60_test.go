package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

type lr60Bundle struct {
	data     []byte
	first, n int
}

func lr60BundleBytes(gs []lr60Group, split bool) []byte {
	b := lr60v(nil, len(gs))
	if !split {
		for _, g := range gs {
			b = lr60blob(b, g.raw)
		}
		return b
	}
	for _, g := range gs {
		b = lr60v(b, len(g.payload))
		for _, r := range g.rows {
			b = lr60v(b, len(r))
		}
	}
	for _, g := range gs {
		b = append(b, g.payload...)
	}
	for s := range gs[0].rows {
		for _, g := range gs {
			b = append(b, g.rows[s]...)
		}
	}
	return b
}
func lr60BundleDecode(data []byte, rows int, split bool) ([][]byte, error) {
	r := lr60Reader{b: data}
	n := r.u()
	if r.bad || n <= 0 || n > 128 {
		return nil, fmt.Errorf("bundle group count")
	}
	out := make([][]byte, n)
	if !split {
		for i := range out {
			out[i] = r.take(r.u())
		}
	} else {
		l := make([][9]int, n)
		for i := range l {
			for j := 0; j <= rows; j++ {
				l[i][j] = r.u()
			}
		}
		v := make([][9][]byte, n)
		for j := 0; j <= rows; j++ {
			for i := range v {
				v[i][j] = r.take(l[i][j])
			}
		}
		for i, x := range v {
			out[i] = repIXPackComp(x[0], x[1:rows+1])
		}
	}
	if r.bad || len(r.b) != 0 {
		return nil, fmt.Errorf("bundle extent")
	}
	return out, nil
}
func lr60Bundler(gs []lr60Group, target, limit int, cdc, split bool) []lr60Bundle {
	var out []lr60Bundle
	for i := 0; i < len(gs); {
		j, size := i, 0
		for j < len(gs) {
			x := gs[j]
			if j > i && size+len(x.raw) > limit {
				break
			}
			size += len(x.raw)
			j++
			if !cdc && j-i >= target {
				break
			}
			if cdc {
				h := sha256.Sum256(x.raw)
				if j-i >= 2*target || (j-i >= max(1, target/2) && int(h[0])%target == 0) {
					break
				}
			}
		}
		out = append(out, lr60Bundle{lr60BundleBytes(gs[i:j], split), i, j - i})
		i = j
	}
	return out
}
func lr60BundleFile(f lr60File, group []lr60Bundle, split bool) lr60File {
	a := bytes.Clone(f.meta)
	mode := 0
	if split {
		mode = 1
	}
	a = append(a, byte(mode))
	a = lr60v(a, len(group))
	for _, g := range group {
		a = lr60v(a, g.n)
	}
	f.meta = a
	return f
}
func lr60ColdBytes(c *packCompressor, b []byte) int {
	if len(b) <= repDirectMax {
		q, _ := c.encode(b)
		return len(q)
	}
	p := lr60Pricer()
	p.blob(b)
	return p.payload + p.desc
}
func TestLR60BundledPricing(t *testing.T) {
	fs := lr60Load(t)
	coldPrice := newPackCompressor()
	for _, f := range fs {
		var cost []int
		for _, g := range f.groups {
			cost = append(cost, lr60ColdBytes(coldPrice, g.raw))
		}
		slices.Sort(cost)
		avg := 0
		for _, n := range cost {
			avg += n
		}
		t.Logf("stock-cold	%s	%d	%d	%d", f.name, len(cost), avg/len(cost), cost[len(cost)*95/100])
	}
	for _, target := range []int{2, 4, 8, 16, 32} {
		for _, cdc := range []bool{false, true} {
			for _, split := range []bool{false, true} {
				mode := fmt.Sprintf("target=%d/cdc=%v/split=%v", target, cdc, split)
				sum, held := lr60Pricer(), lr60Pricer()
				for _, f := range fs {
					bundles := lr60Bundler(f.groups, target, 64<<10, cdc, split)
					n := len(f.groups[0].rows)
					var cs, restored [][]byte
					var loads []int
					for _, b := range bundles {
						buf, e := lr60BundleDecode(b.data, n, split)
						if e != nil || len(buf) != b.n {
							t.Fatal(f.name, mode, e)
						}
						cold := lr60ColdBytes(coldPrice, b.data)
						for i, v := range buf {
							if !bytes.Equal(v, f.groups[b.first+i].raw) {
								t.Fatal("reconstruction", f.name, mode, b.first+i)
							}
							restored = append(restored, v)
							loads = append(loads, cold)
						}
						cs = append(cs, b.data)
					}
					// The strongest final shape must prove complete native reconstruction.
					if target == 8 && cdc {
						raw, e := ma100Decode(f.name, f.meta, restored)
						if e != nil {
							t.Fatal(f.name, mode, e)
						}
						want := bytes.TrimSpace(lr60read(t, filepath.Join(os.Getenv("LR60_CORPUS"), f.name, "source.sha")))
						if fmt.Sprintf("%x", sha256.Sum256(raw)) != string(want) {
							t.Fatal("full native bytes", f.name, mode)
						}
					}
					a := lr60BundledCharge(f, bundles, split)
					p := lr60Pricer()
					p.charge(a, cs, nil)
					sum.charge(a, cs, nil)
					if !lr60Discovery(f.name) {
						held.charge(a, cs, nil)
					}
					slices.Sort(loads)
					var avg int
					for _, v := range loads {
						avg += v
					}
					t.Logf("bundle\t%s\t%s\t%d\t%d\t%d\t%d\t%d\t%d\t%d", f.name, mode, len(f.groups), len(bundles), p.total(), p.nodes, p.dups, avg/len(loads), loads[len(loads)*95/100])
				}
				lr60Print(t, "BUNDLE_GLOBAL", mode, sum)
				lr60Print(t, "BUNDLE_HELDOUT", mode, held)
			}
		}
	}
}
func lr60BundledCharge(f lr60File, group []lr60Bundle, split bool) lr60File {
	return lr60BundleFile(f, group, split)
}
