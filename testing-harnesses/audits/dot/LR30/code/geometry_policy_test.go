//go:build linux

package main

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"sort"
	"testing"
)

type lr30Key struct{ frame, block int }
type lr30Cell struct {
	k                   lr30Key
	packed, reach, wire int64
}
type lr30Query struct {
	id, shape string
	key       lr30Key
	off, n    int64
}
type lr30Hit struct{ rec, chunks, plain int64 }
type lr30Run struct {
	footprint int64
	logical   int64
	hits      map[string]lr30Hit
	ok        bool
}

func lr30Prior(t *testing.T, wire, plain []byte) ([]lr30Cell, []lr30Query, int64) {
	t.Helper()
	var modeled, literal bytes.Buffer
	m, e := repZSParse(bytes.NewReader(wire), io.Discard, &modeled, repZSOptions{})
	if e != nil {
		t.Fatal(e)
	}
	x, e := repZSParse(bytes.NewReader(wire), io.Discard, &literal, repZSOptions{NoSeqModel: true})
	if e != nil || len(m.UnitSizes) != len(x.UnitSizes) {
		t.Fatalf("alternate units: %v", e)
	}
	r, e := zsBlockReach(m.Skeleton, bytes.NewReader(modeled.Bytes()), bytes.NewReader(plain))
	if e != nil {
		t.Fatal(e)
	}
	ls, e := zsBlockSizes(bytes.NewReader(wire), int64(len(wire)), m.Skeleton)
	if e != nil {
		t.Fatal(e)
	}
	ss, e := zsLayout(m.Skeleton, ls, int64(len(wire)))
	if e != nil {
		t.Fatal(e)
	}
	var cs []lr30Cell
	var qs []lr30Query
	var mo, xo, u, ci int
	var base int64
	for _, sg := range ss {
		if sg.block < 0 {
			continue
		}
		b := m.Skeleton.Frames[sg.frame].Blocks[sg.block]
		if b.Type == repZSBlockCompressed {
			ci++
		}
		if !b.HasUnit() {
			continue
		}
		a, z := int(m.UnitSizes[u]), int(x.UnitSizes[u])
		pm, px := lr29PackUnit(modeled.Bytes()[mo:mo+a]), lr29PackUnit(literal.Bytes()[xo:xo+z])
		base += pm
		mo, xo, u = mo+a, xo+z, u+1
		if !b.Model || sg.n < 128 {
			continue
		}
		k := lr30Key{sg.frame, sg.block}
		cs = append(cs, lr30Cell{k, px - pm, int64(r[ci-1]) + int64(b.DecLen), sg.n})
		add := func(shape string, off, n int64) {
			if n > 0 {
				qs = append(qs, lr30Query{fmt.Sprintf("%d.%d.%s", k.frame, k.block, shape), shape, k, off, n})
			}
		}
		mid := sg.off + sg.n/3
		add("calibrate", mid, min(4096, sg.off+sg.n-mid))
		add("held-aligned", sg.off, min(4096, sg.n))
		last := sg.off + sg.n - min(2048, sg.n/2)
		add("held-cross", last, min(4096, int64(len(wire))-last))
	}
	return cs, qs, base
}

func lr30Build(t *testing.T, family, label string, wire []byte, qs []lr30Query, explicit bool, mask map[lr30Key]bool) lr30Run {
	t.Helper()
	l := newAuthLab(t)
	defer l.close()
	key := family + ".tar.zst"
	l.put(key, wire)
	a, b := lr29Bytes(t, l.dir)
	var pick func(int, int) bool
	if mask != nil {
		pick = func(fi, bi int) bool { return mask[lr30Key{fi, bi}] }
	}
	root, _, e := l.s.repConstructOptZstd(l.man(key), bytes.NewReader(wire), nil, 0, true, nil, nil, explicit, pick)
	c, d := lr29Bytes(t, l.dir)
	if errors.Is(e, errRepUnsupported) {
		t.Logf("LR30STORE family=%s lane=%s status=refused alloc=%d logic=%d error=%v", family, label, d-b, c-a, e)
		return lr30Run{}
	}
	if e != nil {
		t.Fatal(e)
	}
	if _, ok := seekOf(t, l.s, root).(*zsSeek); !ok {
		t.Fatal("not native")
	}
	hits := make(map[string]lr30Hit, len(qs))
	for _, q := range qs {
		var gotStat lr30Hit
		repSourceObserver = func(st repReadStats, tr repCodecTrace) {
			gotStat.rec += st.StoredBytes
			gotStat.chunks += st.Chunks
			gotStat.plain += tr.PlainBytes
		}
		got, e := seekRead(t, l.s, root, q.off, q.n)
		repSourceObserver = nil
		if e != nil || !bytes.Equal(got, wire[q.off:q.off+q.n]) {
			t.Fatalf("%s %s orig=%v", label, q.id, e)
		}
		hits[q.id] = gotStat
		t.Logf("LR30TOUCH family=%s lane=%s query=%s shape=%s off=%d len=%d record=%d chunks=%d plain=%d", family, label, q.id, q.shape, q.off, q.n, gotStat.rec, gotStat.chunks, gotStat.plain)
	}
	var out bytes.Buffer
	src := l.s.newRepSource(root.Descs, nil)
	tmp := &repEnv{Src: src, Limits: repProdLimits}
	n, _, err := tmp.reconstruct(root.Rep, io.Writer(&out))
	src.close()
	if err != nil || n != int64(len(wire)) || !bytes.Equal(out.Bytes(), wire) {
		t.Fatalf("whole %s %v", label, err)
	}
	t.Logf("LR30STORE family=%s lane=%s status=admitted alloc=%d logic=%d queries=%d exact=true", family, label, d-b, c-a, len(qs))
	return lr30Run{d - b, c - a, hits, true}
}

func lr30Select(cs []lr30Cell, value map[lr30Key]float64, budget int64) (map[lr30Key]bool, int64) {
	cs = append([]lr30Cell(nil), cs...)
	sort.SliceStable(cs, func(i, j int) bool {
		x, y := cs[i], cs[j]
		return value[x.k]/float64(max(1, x.packed)) > value[y.k]/float64(max(1, y.packed))
	})
	var sum int64
	out := map[lr30Key]bool{}
	for _, x := range cs {
		if value[x.k] <= 0 || sum+x.packed > budget {
			continue
		}
		sum += x.packed
		out[x.k] = true
	}
	return out, sum
}

func TestLR30GeometryPolicy(t *testing.T) {
	for _, family := range []string{"lua", "zstd-src-fragment", "lua-next", "nginx"} {
		t.Run(family, func(t *testing.T) {
			wire, plain := lr29Load(t, family+".tar.zst"), lr29Load(t, family+".tar")
			cs, qs, base := lr30Prior(t, wire, plain)
			if len(cs) < 5 {
				t.Fatal("insufficient model cells")
			}
			model := lr30Build(t, family, "model", wire, qs, false, nil)
			if !model.ok {
				t.Fatal("ordinary model unexpectedly refused")
			}
			explicit := lr30Build(t, family, "explicit", wire, qs, true, nil)
			reach, observed, pilot := map[lr30Key]float64{}, map[lr30Key]float64{}, map[lr30Key]float64{}
			var samples []lr30Key
			for i, c := range cs {
				reach[c.k] = float64(c.reach) * float64(c.wire)
				if !explicit.ok {
					continue
				}
				id := fmt.Sprintf("%d.%d.calibrate", c.k.frame, c.k.block)
				delta := max(0, model.hits[id].rec-explicit.hits[id].rec)
				observed[c.k] = float64(delta)
				if i%3 == 0 {
					pilot[c.k] = float64(delta)
					samples = append(samples, c.k)
				}
			}
			if explicit.ok {
				for _, c := range cs {
					o := c.k
					if _, ok := pilot[o]; !ok {
						best := 1 << 30
						var chosen lr30Key
						for _, s := range samples {
							if s.frame != o.frame {
								continue
							}
							d := max(s.block-o.block, o.block-s.block)
							if d < best {
								best, chosen = d, s
							}
						}
						if best != 1<<30 {
							pilot[o] = pilot[chosen]
						}
					}
				}
				for _, c := range cs {
					observed[c.k] *= float64(c.wire)
					pilot[c.k] *= float64(c.wire)
				}
			}
			for _, pct := range []int64{5, 12} {
				for _, lane := range []string{"reach", "pack", "pilot"} {
					if lane != "reach" && !explicit.ok {
						continue
					}
					value := map[string]map[lr30Key]float64{"reach": reach, "pack": observed, "pilot": pilot}[lane]
					picks, price := lr30Select(cs, value, base*pct/100)
					if len(picks) == 0 {
						t.Logf("LR30POLICY family=%s lane=%s pct=%d selected=0", family, lane, pct)
						continue
					}
					name := fmt.Sprintf("%s-%d", lane, pct)
					candidate := lr30Build(t, family, name, wire, qs, false, picks)
					if !candidate.ok {
						continue
					}
					t.Logf("LR30POLICY family=%s lane=%s pct=%d selected=%d cells=%d pilotSamples=%d nominal=%d budget=%d allocatedDelta=%d", family, name, pct, len(picks), len(cs), len(samples), price, base*pct/100, candidate.footprint-model.footprint)
				}
			}
		})
	}
}
