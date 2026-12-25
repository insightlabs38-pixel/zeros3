package main

import (
	"bytes"
	"crypto/sha256"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"
	"time"
)

func TestBacklogRepeatReuse408(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_251_ROOT")
	var paths []string
	for _, pat := range []string{"wholetrace47/corpus/*.go.txt", "dex111-corpus/*.dex", "elf116-corpus/*.elf", "clr112-corpus/*.dll"} {
		f, e := filepath.Glob(filepath.Join(root, pat))
		if e != nil {
			t.Fatal(e)
		}
		paths = append(paths, f...)
	}
	var srcs [][]byte
	for _, p := range paths {
		b, e := os.ReadFile(p)
		if e != nil {
			t.Fatal(e)
		}
		if len(b) >= 64<<10 {
			srcs = append(srcs, b[:min(len(b), 1<<20)])
			t.Logf("actual source=%s bytes=%d sha=%x", p, len(srcs[len(srcs)-1]), sha256.Sum256(srcs[len(srcs)-1]))
		}
	}
	if len(srcs) < 20 {
		t.Fatal("actual distinct source coverage", len(srcs))
	}
	costs := []map[uint64]float64{}
	size := []int64{}
	dead := []int64{}
	fix := []bool{}
	for i, b := range srcs {
		if i >= 48 {
			break
		}
		data := b

		s, e := OpenStore(t.TempDir())
		if e != nil {
			t.Fatal(e)
		}
		rows := map[[32]byte][]byte{}
		var batch []compactCandidate
		c := newCDCChunker(bytes.NewReader(data))
		for {
			v, e := c.nextView()
			if e == io.EOF {
				break
			}
			if e != nil {
				t.Fatal(e)
			}
			h := sha256.Sum256(v)
			if rows[h] == nil {
				rows[h] = bytes.Clone(v)
				batch = append(batch, compactCandidate{sum: h, size: int64(len(v))})
			}
		}
		c.release()
		p, _, e := s.stagePack(tierHot, batch, func(h [32]byte) ([]byte, error) { return rows[h], nil }, func(_ compactCandidate, e error) error { return e }, newBlockCompressor(true, 0))
		if e != nil {
			t.Fatal(e)
		}
		info, entries, e := verifyPackFile(p)
		if e != nil {
			t.Fatal(e)
		}
		info, e = s.publishPack(tierHot, p, entries)
		if e != nil {
			t.Fatal(e)
		}
		st := s.packSnap()
		idx := slices.IndexFunc(st.packs, func(p packInfo) bool { return p.id == info.id })
		if idx < 0 {
			t.Fatal("missing pack")
		}
		k, e := st.sketch(packUsage{idx: int32(idx), ID: info.id, tier: tierHot}, .875)
		if e != nil {
			t.Fatal(e)
		}
		m := map[uint64]float64{}
		for _, seg := range k.segs {
			m[seg.h] += float64(seg.cost)
		}
		if info.deflated == 0 {
			s.Close()
			continue
		}
		costs = append(costs, m)
		size = append(size, info.size)
		dead = append(dead, 0)
		fix = append(fix, false)
		t.Logf("native pack=%s size=%d records=%d segments=%d unique=%d", info.id, info.size, len(k.recs), len(k.segs), len(m))
		s.Close()
	}
	for _, n := range []int{8, 16, min(32, len(costs))} {
		if n > len(costs) {
			t.Fatal("actual eligible packs", len(costs))
		}
		for _, mode := range []string{"mixed", "fixed", "dead"} {
			d := slices.Clone(dead[:n])
			f := slices.Clone(fix[:n])
			if mode == "fixed" {
				f[0], f[1] = true, true
			}
			if mode == "dead" {
				for i := range d {
					d[i] = size[i] / int64(3+i%4)
				}
			}
			a, g := repeatGroup(costs[:n], d, size[:n], f)
			b, h := repeatGroup408Reuse(costs[:n], d, size[:n], f)
			if !slices.Equal(a, b) || !slices.Equal(g, h) {
				t.Fatal("exact native selection/gain", n, mode, a, b, g, h)
			}
			for rep := range 3 {
				for j := range 2 {
					which := (rep + j) % 2
					var x, y runtime.MemStats
					runtime.ReadMemStats(&x)
					at := time.Now()
					for range 10 {
						if which == 0 {
							a, g = repeatGroup(costs[:n], d, size[:n], f)
						} else {
							b, h = repeatGroup408Reuse(costs[:n], d, size[:n], f)
						}
					}
					wall := time.Since(at)
					runtime.ReadMemStats(&y)
					if !slices.Equal(a, b) || !slices.Equal(g, h) {
						t.Fatal("rotated exact selection/gain")
					}
					t.Logf("packs=%d mode=%s rep=%d incremental=%t wall=%s alloc=%d selected=%d", n, mode, rep, which == 1, wall, y.TotalAlloc-x.TotalAlloc, len(slices.DeleteFunc(slices.Clone(a), func(v bool) bool { return !v })))
				}
			}
		}
	}
}
