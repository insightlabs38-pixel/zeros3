package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"math/bits"
	"os"
	"path/filepath"
	"testing"
)

func TestMA312SlotEvidence(t *testing.T) {
	defer ma309InheritedPolicy.Store(0)
	for _, capm := range []int{8, 32} {
		for scenario := 0; scenario < 5; scenario++ {
			for arm := 0; arm < 3; arm++ {
				dir := t.TempDir()
				st := new(remoteStats)
				ma309InheritedPolicy.Store(0)
				c := openRemoteDiskCache(dir, int64(capm)<<20, st)
				if c == nil {
					t.Fatal("cache")
				}
				// Fit a full immutable prior working set near 90% of identical physical
				// capacity; objects own between one and 12 contiguous cached slots.
				var widths []int
				var charge int64
				for i := 0; ; i++ {
					size := 1 + (i*17%31)%12
					alloc := (int64(size)*c.slot() + c.block - 1) / c.block * c.block
					if charge+alloc > c.limit*9/10 {
						break
					}
					charge += alloc
					widths = append(widths, size)
				}
				n := len(widths)
				name := func(i int) string {
					if i < n {
						return fmt.Sprintf("prior-%05d.rpc", i)
					}
					return fmt.Sprintf("next-%05d.rpc", i-n)
				}
				buf := make([]byte, remotePageBytes)
				makePage := func(id, idx int) []byte {
					binary.LittleEndian.PutUint64(buf, uint64(id))
					binary.LittleEndian.PutUint64(buf[8:], uint64(idx))
					return buf
				}
				for i, w := range widths {
					for k := 0; k < w; k++ {
						c.put(name(i), int64(k), makePage(i, k))
					}
				}
				c.close()
				c = openRemoteDiskCache(dir, int64(capm)<<20, st)
				if c == nil {
					t.Fatal("reopen")
				}
				var seen ma310Evidence
				var hitWindow, repeatWindow uint64
				var firstFlags, activeFlags int
				var phases [4]int
				before := st.DiskEvictions.Load()
				for phase := 0; phase < 4; phase++ {
					for obj, width := range widths {
						id := obj
						switch scenario {
						case 1:
							id += n
						case 2:
							if phase == 0 {
								id += n
							}
						case 3:
							if obj%2 == 1 {
								id += n
							}
						case 4:
							if phase < 2 && obj%8 != 0 {
								id += n
							}
						}
						key := name(id)
						for idx := 0; idx < width; idx++ {
							data, ok := c.get(key, int64(idx), len(buf))
							hitWindow <<= 1
							repeatWindow <<= 1
							if ok {
								hitWindow |= 1
								if !bytes.Equal(data, makePage(id, idx)) {
									t.Fatal(scenario, arm, id, idx, "different page")
								}
								continue
							}
							phases[phase]++
							evkey := key
							if arm == 2 {
								evkey = fmt.Sprintf("%s/%d", key, idx)
							}
							policy := int32(0)
							if seen.observe(evkey) {
								repeatWindow |= 1
								if arm != 0 && bits.OnesCount64(repeatWindow) >= 16 && bits.OnesCount64(hitWindow) <= 16 {
									policy = 1
									activeFlags++
									if phase == 0 {
										firstFlags++
									}
								}
							}
							ma309InheritedPolicy.Store(policy)
							c.put(key, int64(idx), makePage(id, idx))
						}
					}
				}
				fmt.Printf("MA312 %d %d %d objects=%d misses=%v phase0_flags=%d all_flags=%d ev=%d bytes=%d\n", capm, scenario, arm, n, phases, firstFlags, activeFlags, st.DiskEvictions.Load()-before, c.bytes())
				c.close()
				if e := os.RemoveAll(filepath.Clean(dir)); e != nil {
					t.Fatal(e)
				}
			}
		}
	}
}

// Bounded evidence only: four exact 64-bit fingerprints in each of 1,024
// sets; no per-object allocations, no cache membership proof, and no grant
// to bypass an actual verification or a budget check.
type ma310Evidence struct {
	bins [1024][4]uint64
	next [1024]uint8
}

func (m *ma310Evidence) observe(key string) bool {
	d := sha256.Sum256([]byte(key))
	h := binary.LittleEndian.Uint64(d[:8]) | 1
	i := binary.LittleEndian.Uint16(d[8:10]) & 1023
	b := &m.bins[i]
	for _, v := range b {
		if v == h {
			return true
		}
	}
	b[m.next[i]&3] = h
	m.next[i]++
	return false
}
