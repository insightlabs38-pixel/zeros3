package main

import (
	"bytes"
	"crypto/sha256"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"syscall"
	"testing"
	"time"
)

const prefix892Group uint32 = 1 << 31

var prefix892Mode, prefix892Check bool
var prefix892Tables, prefix892IDs, prefix892Colliding, prefix892Groups int64

func prefix892Key(b []byte, k int) uint32 {
	var x uint32
	for _, c := range b[:k] {
		x = x<<8 | uint32(c)
	}
	return x
}
func prefix892New(ids []repIXIdentity, k0 int) *repIXPrefixIndex {
	p := &repIXPrefixIndex{k0: k0, ids: ids, widths: make([]uint8, len(ids)), first892: make(map[uint32]uint32, len(ids))}
	var group [][]uint32
	for i := range ids {
		p.widths[i] = uint8(k0)
		k := prefix892Key(ids[i][:], k0)
		if v, ok := p.first892[k]; !ok {
			p.first892[k] = uint32(i) + 1
		} else if v&prefix892Group == 0 {
			group = append(group, []uint32{v - 1, uint32(i)})
			p.first892[k] = prefix892Group | uint32(len(group))
		} else {
			g := int(v&^prefix892Group) - 1
			group[g] = append(group[g], uint32(i))
		}
	}
	common := func(a, b uint32) int {
		n := 0
		for n < 32 && ids[a][n] == ids[b][n] {
			n++
		}
		return n
	}
	for _, g := range group {
		slices.SortFunc(g, func(a, b uint32) int { return repIXCompareID(&ids[a], &ids[b]) })
		lo := len(p.order)
		p.order = append(p.order, g...)
		p.groups892 = append(p.groups892, [2]int{lo, len(p.order)})
		for pos, i := range g {
			n := k0
			if pos > 0 {
				n = max(n, common(i, g[pos-1])+1)
			}
			if pos+1 < len(g) {
				n = max(n, common(i, g[pos+1])+1)
			}
			p.widths[i] = uint8(n)
			if n > k0 {
				p.collisions++
			}
		}
	}
	p.keys = make([]uint64, len(p.order))
	for pos, i := range p.order {
		for _, b := range ids[i][:8] {
			p.keys[pos] = p.keys[pos]<<8 | uint64(b)
		}
	}
	prefix892Tables++
	prefix892IDs += int64(len(ids))
	prefix892Colliding += int64(len(p.order))
	prefix892Groups += int64(len(group))
	if prefix892Check {
		prefix892Mode = false
		old := repIXNewPrefixIndex(ids, k0)
		prefix892Mode = true
		if !slices.Equal(old.widths, p.widths) || old.Collisions() != p.Collisions() {
			panic("actual exact prefix widths")
		}
		for i := range ids {
			a, ea := old.Put(nil, uint32(i))
			b, eb := p.Put(nil, uint32(i))
			if !bytes.Equal(a, b) || (ea == nil) != (eb == nil) {
				panic("exact actual put")
			}
			if ea == nil {
				j, rest, e := p.Get(b)
				if e != nil || int(j) != i || len(rest) != 0 {
					panic("exact actual get")
				}
			}
		}
	}
	return p
}
func prefix892CPU() time.Duration {
	var r syscall.Rusage
	_ = syscall.Getrusage(syscall.RUSAGE_SELF, &r)
	return time.Duration(r.Utime.Nano() + r.Stime.Nano())
}
func TestBacklogPrefix892(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_892_ROOT")
	for _, name := range []string{"kiss-228.dex", "kiss-229.dex", "calendar-23.dex", "calendar-25.dex", "loop-20300.dex", "loop-20302.dex"} {
		t.Run(name, func(t *testing.T) {
			raw, e := os.ReadFile(filepath.Join(root, "dex111-corpus", name))
			if e != nil {
				t.Fatal(e)
			}
			var meta []byte
			var comps [][]byte
			for _, mode := range []bool{false, true} {
				prefix892Mode = mode
				prefix892Check = mode
				r := bytes.NewReader(raw)
				f, e := repDXParse(r, int64(len(raw)), repDXLimits{MaxFile: 32 << 20})
				if e != nil {
					t.Fatal(e)
				}
				var c [][]byte
				rep, e := repDXEncodeAt(f, r, repDXStreamConfig{Auto: 12, TempDir: t.TempDir(), Cut: func(r io.ReaderAt, s []repDXSec) ([]int, error) { return repMCUnitCutAt(r, s, 4096) }, Emit: func(b []byte) error { c = append(c, bytes.Clone(b)); return nil }})
				if e != nil {
					t.Fatal(e)
				}
				if !mode {
					meta, comps = rep.Meta, c
				} else {
					if !bytes.Equal(meta, rep.Meta) || len(c) != len(comps) {
						t.Fatal("native component geometry")
					}
					for i := range c {
						if !bytes.Equal(c[i], comps[i]) {
							t.Fatal("exact component stream", i)
						}
					}
				}
				out, e := repDXDecode(rep.Meta, c)
				if e != nil || !bytes.Equal(raw, out) {
					t.Fatal("exact native decode", e)
				}
			}
			prefix892Check = false
			for n := 0; n < 4; n++ {
				for j := 0; j < 2; j++ {
					mode := (n + j) % 2
					prefix892Mode = mode == 1
					prefix892Tables, prefix892IDs, prefix892Colliding, prefix892Groups = 0, 0, 0, 0
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					at, cpu := time.Now(), prefix892CPU()
					got, e := repDXDecode(meta, comps)
					wall, spent := time.Since(at), prefix892CPU()-cpu
					runtime.ReadMemStats(&b)
					if e != nil || !bytes.Equal(raw, got) {
						t.Fatal("exact full native body", e)
					}
					t.Logf("prefix892 name=%s pair=%d mode=%d bytes=%d alloc=%d calls=%d cpu=%s wall=%s tables=%d ids=%d colliding=%d groups=%d sha=%x", name, n, mode, len(raw), b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs, spent, wall, prefix892Tables, prefix892IDs, prefix892Colliding, prefix892Groups, sha256.Sum256(got))
				}
			}
			prefix892Mode = false
		})
	}
}
