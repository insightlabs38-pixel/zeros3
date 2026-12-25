package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"syscall"
	"testing"
	"time"
)

const prefix895Group uint32 = 1 << 31

var prefix895Mode, prefix895Check bool
var prefix895Tables, prefix895IDs, prefix895Colliding, prefix895Groups int64

func prefix895Key(b []byte, k int) uint32 {
	var x uint32
	for _, c := range b[:k] {
		x = x<<8 | uint32(c)
	}
	return x
}
func prefix895New(ids []repIXIdentity, k0 int) *repIXPrefixIndex {
	p := &repIXPrefixIndex{k0: k0, ids: ids, widths: make([]uint8, len(ids)), first895: make(map[uint32]uint32, len(ids))}
	var group [][]uint32
	for i := range ids {
		p.widths[i] = uint8(k0)
		k := prefix895Key(ids[i][:], k0)
		if v, ok := p.first895[k]; !ok {
			p.first895[k] = uint32(i) + 1
		} else if v&prefix895Group == 0 {
			group = append(group, []uint32{v - 1, uint32(i)})
			p.first895[k] = prefix895Group | uint32(len(group))
		} else {
			g := int(v&^prefix895Group) - 1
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
		p.groups895 = append(p.groups895, [2]int{lo, len(p.order)})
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
	prefix895Tables++
	prefix895IDs += int64(len(ids))
	prefix895Colliding += int64(len(p.order))
	prefix895Groups += int64(len(group))
	if prefix895Check {
		prefix895Mode = false
		old := repIXNewPrefixIndex(ids, k0)
		prefix895Mode = true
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
func prefix895CPU() time.Duration {
	var r syscall.Rusage
	_ = syscall.Getrusage(syscall.RUSAGE_SELF, &r)
	return time.Duration(r.Utime.Nano() + r.Stime.Nano())
}
func TestBacklogPrefixCLR895(t *testing.T) {
	files, e := filepath.Glob(filepath.Join(os.Getenv("ZEROS3_BACKLOG_895_ROOT"), "clr112-corpus", "*.dll"))
	if e != nil || len(files) != 5 {
		t.Fatal("actual corpus", e, len(files))
	}
	for _, name := range files {
		t.Run(filepath.Base(name), func(t *testing.T) {
			raw, e := os.ReadFile(name)
			if e != nil {
				t.Fatal(e)
			}
			var meta []byte
			var comps [][]byte
			for _, mode := range []bool{false, true} {
				prefix895Mode = mode
				prefix895Check = mode
				r := bytes.NewReader(raw)
				f, e := repCLParse(r, int64(len(raw)), repCLLimits{})
				if e != nil {
					t.Fatal(e)
				}
				var c [][]byte
				rep, e := repCLEncodeAt(f, r, repCLStreamConfig{Auto: 12, TempDir: t.TempDir(), Cut: func(r io.ReaderAt, s []repIXSec) ([]int, error) { return repMCUnitCutAt(r, s, 4096) }, Emit: func(b []byte) error { c = append(c, bytes.Clone(b)); return nil }})
				if e != nil {
					t.Fatal(e)
				}
				if !mode {
					meta, comps = rep.Meta, c
				} else {
					if !bytes.Equal(meta, rep.Meta) || len(c) != len(comps) {
						t.Fatal("exact CLR representation")
					}
					for i := range c {
						if !bytes.Equal(c[i], comps[i]) {
							t.Fatal("exact CLR component", i)
						}
					}
				}
				got, e := repCLDecode(rep.Meta, c)
				if e != nil || !bytes.Equal(got, raw) {
					t.Fatal("native complete CLR replay", e)
				}
			}
			prefix895Check = false
			for rep := 0; rep < 6; rep++ {
				for j := 0; j < 2; j++ {
					mode := (rep + j) % 2
					prefix895Mode = mode == 1
					prefix895Tables, prefix895IDs, prefix895Colliding, prefix895Groups = 0, 0, 0, 0
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					at, cpu := time.Now(), prefix895CPU()
					got, e := repCLDecode(meta, comps)
					used, wall := prefix895CPU()-cpu, time.Since(at)
					runtime.ReadMemStats(&b)
					if e != nil || !bytes.Equal(raw, got) {
						t.Fatal("native whole CLR", e)
					}
					t.Logf("clr895 name=%s pair=%d mode=%d alloc=%d calls=%d cpu=%s wall=%s tables=%d ids=%d colliding=%d groups=%d sha=%x", filepath.Base(name), rep, mode, b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs, used, wall, prefix895Tables, prefix895IDs, prefix895Colliding, prefix895Groups, sha256.Sum256(got))
				}
			}
			prefix895Mode = false
		})
	}
}
func TestBacklogPrefixGeometry895(t *testing.T) {
	for _, n := range []int{0, 1, 8, 128, 1024, 16384, 131072} {
		for _, kind := range []int{0, 1, 2} {
			for _, k := range []int{1, 2, 3, 4} {
				if n > 16384 && k < 3 {
					continue
				}
				ids := make([]repIXIdentity, n)
				for i := range ids {
					var b [8]byte
					binary.LittleEndian.PutUint64(b[:], uint64(i))
					ids[i] = sha256.Sum256(b[:])
					if kind == 1 {
						for j := 0; j < k; j++ {
							ids[i][j] = 77
						}
					}
					if kind == 2 && i > 0 && i%5 == 0 {
						ids[i] = ids[i-1]
					}
				}
				prefix895Mode = false
				old := repIXNewPrefixIndex(ids, k)
				prefix895Mode = true
				prefix895Check = false
				next := repIXNewPrefixIndex(ids, k)
				if !slices.Equal(old.widths, next.widths) || old.Collisions() != next.Collisions() {
					t.Fatal("exact geometry", n, kind, k)
				}
				compare := func(b []byte) {
					u, a, e := old.Get(b)
					v, c, f := next.Get(b)
					if u != v || !bytes.Equal(a, c) || (e == nil) != (f == nil) || (e != nil && e.Error() != f.Error()) {
						t.Fatal("exact ordinary prefix result", n, kind, k, u, v, e, f)
					}
				}
				for i := range ids {
					a, e := old.Put(nil, uint32(i))
					b, f := next.Put(nil, uint32(i))
					if !bytes.Equal(a, b) || (e == nil) != (f == nil) || (e != nil && e.Error() != f.Error()) {
						t.Fatal("exact put", n, kind, k)
					}
					if i%max(1, n/64) == 0 {
						for l := 0; l <= len(a); l++ {
							compare(a[:l])
						}
						var not [4]byte
						binary.LittleEndian.PutUint32(not[:], uint32(i+514313))
						compare(not[:])
					}
				}
				// Retained bytes distinguished from transient object allocation; isolated table constructions.
				old, next = nil, nil
				if n > 0 && (n == 1024 || n == 131072) {
					for mode := 0; mode < 2; mode++ {
						prefix895Mode = mode == 1
						runtime.GC()
						var a, b, c runtime.MemStats
						runtime.ReadMemStats(&a)
						at, cpu := time.Now(), prefix895CPU()
						p := repIXNewPrefixIndex(ids, k)
						wall, used := time.Since(at), prefix895CPU()-cpu
						runtime.ReadMemStats(&b)
						runtime.GC()
						runtime.ReadMemStats(&c)
						runtime.KeepAlive(p)
						t.Logf("geometry895 n=%d kind=%d k=%d mode=%d alloc=%d heapdelta=%d cpu=%s wall=%s", n, kind, k, mode, b.TotalAlloc-a.TotalAlloc, int64(c.HeapAlloc)-int64(a.HeapAlloc), used, wall)
					}
				}
				prefix895Mode = false
			}
		}
	}
}
