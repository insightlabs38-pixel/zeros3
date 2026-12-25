package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"io"
	"math/bits"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"syscall"
	"testing"
	"time"
)

var prefix902Mode int

func home902(key uint32, shift uint) int { return int(uint64(key) * 11400714819323198485 >> shift) }
func (p *repIXPrefixIndex) find902(key uint32) (uint32, bool) {
	at := home902(key, p.shift902)
	mask := len(p.slots902) - 1
	for i := 0; i <= p.probe902; i++ {
		v := p.slots902[at]
		if v == 0 {
			return 0, false
		}
		ord := v - 1
		if v&repIXPrefixGroup != 0 {
			g := p.groups[int(v&^repIXPrefixGroup)-1]
			ord = p.order[g[0]]
		}
		if repIXPrefixKey(p.ids[ord][:], p.k0) == key {
			return v, true
		}
		at = (at + 1) & mask
	}
	return 0, false
}

// Test-only exact compact ordinal table. Reuse existing identity bytes as the
// exact key, record max actual insertion displacement to bound absent probes.
func prefix902Ordinal(ids []repIXIdentity, k0 int) *repIXPrefixIndex {
	n := len(ids)
	if n < 1024 || uint64(n) >= uint64(repIXPrefixGroup) || k0 < 2 || k0 > 4 || uint64(n)*8 > uint64(1)<<(8*k0) {
		return nil
	}
	var sample [1024]uint32
	for i := range sample {
		sample[i] = repIXPrefixKey(ids[i][:], k0)
	}
	slices.Sort(sample[:])
	coll := 0
	for lo := 0; lo < len(sample); {
		hi := lo + 1
		for hi < len(sample) && sample[hi] == sample[lo] {
			hi++
		}
		if hi-lo > 1 {
			coll += hi - lo
		}
		lo = hi
	}
	if coll > len(sample)/8 {
		return nil
	}
	size := 1 << bits.Len(uint(n+n/2-1))
	shift := uint(64 - bits.Len(uint(size-1)))
	slots := make([]uint32, size)
	mask := size - 1
	maxProbe := 0
	type group struct{ first, count uint32 }
	var groups []group
	coll = 0
	keyOf := func(v uint32) uint32 {
		ord := v - 1
		if v&repIXPrefixGroup != 0 {
			ord = groups[int(v&^repIXPrefixGroup)-1].first
		}
		return repIXPrefixKey(ids[ord][:], k0)
	}
	for i := range ids {
		key := repIXPrefixKey(ids[i][:], k0)
		at := home902(key, shift)
		for probe := 0; ; probe++ {
			if probe > 64 {
				return nil
			}
			v := slots[at]
			if v == 0 {
				slots[at] = uint32(i) + 1
				maxProbe = max(maxProbe, probe)
				break
			}
			if keyOf(v) == key {
				if v&repIXPrefixGroup == 0 {
					groups = append(groups, group{v - 1, 2})
					slots[at] = repIXPrefixGroup | uint32(len(groups))
					coll += 2
				} else {
					groups[int(v&^repIXPrefixGroup)-1].count++
					coll++
				}
				if coll > n/8 {
					return nil
				}
				break
			}
			at = (at + 1) & mask
		}
	}
	p := &repIXPrefixIndex{k0: k0, ids: ids, widths: make([]uint8, n), slots902: slots, shift902: shift, probe902: maxProbe, groups: make([][2]uint32, len(groups)), order: make([]uint32, coll), keys: make([]uint64, coll), collisions: coll}
	var cur uint32
	for i, g := range groups {
		p.groups[i] = [2]uint32{cur, cur}
		cur += g.count
	}
	// The build's representative IDs remain available until collision spans are filled.
	for i := range ids {
		p.widths[i] = uint8(k0)
		key := repIXPrefixKey(ids[i][:], k0)
		at := home902(key, shift)
		for probe := 0; probe <= maxProbe; probe++ {
			v := slots[at]
			if v == 0 {
				panic("verified constructed ordinal lookup")
			}
			if keyOf(v) == key {
				if v&repIXPrefixGroup != 0 {
					g := &p.groups[int(v&^repIXPrefixGroup)-1]
					p.order[g[1]] = uint32(i)
					g[1]++
				}
				break
			}
			at = (at + 1) & mask
		}
	}
	common := func(a, b uint32) int {
		n := 0
		for n < 32 && ids[a][n] == ids[b][n] {
			n++
		}
		return n
	}
	for _, g := range p.groups {
		order := p.order[g[0]:g[1]]
		slices.SortFunc(order, func(a, b uint32) int { return repIXCompareID(&ids[a], &ids[b]) })
		for pos, i := range order {
			w := k0
			if pos > 0 {
				w = max(w, common(i, order[pos-1])+1)
			}
			if pos+1 < len(order) {
				w = max(w, common(i, order[pos+1])+1)
			}
			p.widths[i] = uint8(w)
			p.keys[int(g[0])+pos] = binary.BigEndian.Uint64(ids[i][:8])
		}
	}
	return p
}
func cpu902() time.Duration {
	var r syscall.Rusage
	_ = syscall.Getrusage(syscall.RUSAGE_SELF, &r)
	return time.Duration(r.Utime.Nano() + r.Stime.Nano())
}
func TestBacklogPrefixOrdinal902(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_902_ROOT")
	for _, family := range []string{"dex", "clr"} {
		var names []string
		if family == "dex" {
			for _, n := range []string{"kiss-228.dex", "calendar-23.dex", "calendar-25.dex", "loop-20300.dex", "loop-20302.dex"} {
				names = append(names, filepath.Join(root, "dex111-corpus", n))
			}
		} else {
			var e error
			names, e = filepath.Glob(filepath.Join(root, "clr112-corpus", "*.dll"))
			if e != nil || len(names) != 5 {
				t.Fatal("actual CLR", e)
			}
		}
		for _, name := range names {
			t.Run(filepath.Base(name), func(t *testing.T) {
				raw, e := os.ReadFile(name)
				if e != nil {
					t.Fatal(e)
				}
				var meta []byte
				var comps [][]byte
				for mode := 0; mode < 3; mode++ {
					prefix902Mode = mode
					r := bytes.NewReader(raw)
					var m []byte
					var c [][]byte
					emit := func(b []byte) error { c = append(c, bytes.Clone(b)); return nil }
					if family == "dex" {
						f, e := repDXParse(r, int64(len(raw)), repDXLimits{MaxFile: 32 << 20})
						if e != nil {
							t.Fatal(e)
						}
						rep, e := repDXEncodeAt(f, r, repDXStreamConfig{Auto: 12, TempDir: t.TempDir(), Cut: func(r io.ReaderAt, s []repDXSec) ([]int, error) { return repMCUnitCutAt(r, s, 4096) }, Emit: emit})
						if e != nil {
							t.Fatal(e)
						}
						m = rep.Meta
					} else {
						f, e := repCLParse(r, int64(len(raw)), repCLLimits{})
						if e != nil {
							t.Fatal(e)
						}
						rep, e := repCLEncodeAt(f, r, repCLStreamConfig{Auto: 12, TempDir: t.TempDir(), Cut: func(r io.ReaderAt, s []repIXSec) ([]int, error) { return repMCUnitCutAt(r, s, 4096) }, Emit: emit})
						if e != nil {
							t.Fatal(e)
						}
						m = rep.Meta
					}
					if mode == 0 {
						meta, comps = m, c
					} else {
						if !bytes.Equal(meta, m) || len(comps) != len(c) {
							t.Fatal("exact canonical components")
						}
						for i := range c {
							if !bytes.Equal(comps[i], c[i]) {
								t.Fatal("exact component bytes", i)
							}
						}
					}
				}
				for rep := 0; rep < 3; rep++ {
					for j := 0; j < 3; j++ {
						mode := (rep + j) % 3
						prefix902Mode = mode
						runtime.GC()
						var a, b runtime.MemStats
						runtime.ReadMemStats(&a)
						at, cpu := time.Now(), cpu902()
						var got []byte
						if family == "dex" {
							got, e = repDXDecode(meta, comps)
						} else {
							got, e = repCLDecode(meta, comps)
						}
						wall, spent := time.Since(at), cpu902()-cpu
						runtime.ReadMemStats(&b)
						if e != nil || !bytes.Equal(raw, got) {
							t.Fatal("exact full original", e)
						}
						t.Logf("whole902 family=%s name=%s rep=%d mode=%d alloc=%d calls=%d cpu=%s wall=%s sha=%x", family, filepath.Base(name), rep, mode, b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs, spent, wall, sha256.Sum256(got))
					}
				}
				prefix902Mode = 0
			})
		}
	}
}
func TestBacklogPrefixOrdinalGeometry902(t *testing.T) {
	for _, n := range []int{1024, 16384, 131072} {
		for _, k := range []int{2, 3, 4} {
			if n > 16384 && k == 2 {
				continue
			}
			for _, kind := range []int{0, 1, 2} {
				ids := make([]repIXIdentity, n)
				for i := range ids {
					var z [8]byte
					binary.LittleEndian.PutUint64(z[:], uint64(i))
					ids[i] = sha256.Sum256(z[:])
					if kind == 1 {
						for j := 0; j < k; j++ {
							ids[i][j] = 77
						}
					}
					if kind == 2 && i > 0 && i%5 == 0 {
						ids[i] = ids[i-1]
					}
				}
				old := repIXNewPrefixIndexSorted(ids, k)
				for mode := 1; mode <= 2; mode++ {
					prefix902Mode = mode
					p := repIXNewPrefixIndex(ids, k)
					if !slices.Equal(old.widths, p.widths) || old.Collisions() != p.Collisions() {
						t.Fatal("exact geometry")
					}
					for i := range ids {
						a, e := old.Put(nil, uint32(i))
						b, f := p.Put(nil, uint32(i))
						if !bytes.Equal(a, b) || (e == nil) != (f == nil) {
							t.Fatal("exact put")
						}
						if i%max(1, n/64) == 0 {
							for l := 0; l <= len(a); l++ {
								u, c, e := old.Get(a[:l])
								v, d, f := p.Get(a[:l])
								if u != v || !bytes.Equal(c, d) || (e == nil) != (f == nil) || (e != nil && e.Error() != f.Error()) {
									t.Fatal("exact get")
								}
							}
							var q [4]byte
							binary.LittleEndian.PutUint32(q[:], uint32(i+514313))
							u, c, e := old.Get(q[:])
							v, d, f := p.Get(q[:])
							if u != v || !bytes.Equal(c, d) || (e == nil) != (f == nil) || (e != nil && e.Error() != f.Error()) {
								t.Fatal("exact ordinary unknown prefix")
							}

						}
					}
				}
				old = nil
				for mode := 0; mode < 3; mode++ {
					prefix902Mode = mode
					runtime.GC()
					var a, b, c runtime.MemStats
					runtime.ReadMemStats(&a)
					at, cpu := time.Now(), cpu902()
					p := repIXNewPrefixIndex(ids, k)
					wall, spent := time.Since(at), cpu902()-cpu
					runtime.ReadMemStats(&b)
					runtime.GC()
					runtime.ReadMemStats(&c)
					runtime.KeepAlive(p)
					t.Logf("geometry902 n=%d k=%d kind=%d mode=%d alloc=%d heapdelta=%d probe=%d slots=%d cpu=%s wall=%s", n, k, kind, mode, b.TotalAlloc-a.TotalAlloc, int64(c.HeapAlloc)-int64(a.HeapAlloc), p.probe902, len(p.slots902), spent, wall)
				}
				prefix902Mode = 0
			}
		}
	}
}
