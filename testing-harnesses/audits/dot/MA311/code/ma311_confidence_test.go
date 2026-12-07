package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"math/bits"
	"math/rand"
	"os"
	"strings"
	"testing"
)

func TestMA311RestartConfidence(t *testing.T) {
	defer ma309InheritedPolicy.Store(0)
	for _, capm := range []int{8, 32} {
		n := 380
		if capm == 32 {
			n = 1430
		}
		for shape := 0; shape < 10; shape++ {
			seed := int64(309 + shape)
			for arm := 0; arm < 3; arm++ {
				ma309InheritedPolicy.Store(0)
				dir := t.TempDir()
				st := new(remoteStats)
				c := openRemoteDiskCache(dir, int64(capm)<<20, st)
				if c == nil {
					t.Fatal("cache")
				}
				payload := make([]byte, remotePageBytes)
				for i := range payload {
					payload[i] = byte(i*48 + 19)
				}
				key := func(i int) string {
					if i < n {
						return fmt.Sprintf("old-%05d.rpc", i)
					}
					return fmt.Sprintf("new-%05d.rpc", i-n)
				}
				for i := 0; i < n; i++ {
					binary.LittleEndian.PutUint64(payload, uint64(i))
					c.put(key(i), 0, payload)
				}
				c.close()
				c = openRemoteDiskCache(dir, int64(capm)<<20, st)
				if c == nil {
					t.Fatal("reopen")
				}
				// Control 0 never reorders. Candidates admit inherited reclaim
				// only on previously seen misses of the same object name.
				var seen ma310Evidence
				repeats := 0
				var hitWindow, repeatWindow uint64
				admissions := 0
				rng := rand.New(rand.NewSource(seed))
				zipf := rand.NewZipf(rng, 1.29, 1, uint64(n-1))
				var phaseMiss, phaseWrite [4]int
				before := st.DiskEvictions.Load()
				for i := 0; i < 4*n; i++ {
					step, phase := i%n, i/n
					var id int
					switch shape {
					case 0:
						id = step // unchanged entire old working set
					case 1:
						id = n + step // disjoint recurring working set
					case 2:
						id = step
						if step%2 == 1 {
							id += n
						} // exact half overlap
					case 3:
						id = step
						if phase == 0 {
							id += n
						} // one scan, old returns
					case 4:
						if i%7 == 0 {
							id = int(zipf.Uint64())
						} else {
							id = n + int(zipf.Uint64())
						} // skewed partial overlap
					case 5:
						id = int(zipf.Uint64())
						if phase < 2 && i%3 != 0 {
							id += n
						} else if phase == 3 && i%4 == 0 {
							id += n
						}
					}
					if shape == 6 {
						id = step
						if phase == 0 {
							id = n + step
							if step%8 == 1 {
								id--
							}
						}
					} else if shape == 7 {
						id = n + i%(2*n)
					} else if shape == 8 {
						// Four small bursts of almost entirely new keys;
						// alternating gap requests refer to prior data.
						id = n + int(zipf.Uint64())
						if (step/16)%4 == 3 {
							id = int(zipf.Uint64())
						}
					} else if shape == 9 {
						// Near-disjoint recurrent working set with 1/8 overlap.
						id = step
						if step%8 != 0 {
							id += n
						}
					}
					binary.LittleEndian.PutUint64(payload, uint64(id))
					beforeW := st.DiskWrites.Load()
					got, ok := c.get(key(id), 0, len(payload))
					hitWindow <<= 1
					repeatWindow <<= 1
					if ok {
						hitWindow |= 1
						if !bytes.Equal(got, payload) {
							t.Fatal("cache bytes differ", capm, shape, arm, i, id)
						}
					} else {
						phaseMiss[phase]++
						policy := int32(0)
						if seen.observe(key(id)) {
							repeats++
							repeatWindow |= 1
							if arm == 1 && bits.OnesCount64(repeatWindow) >= 16 && bits.OnesCount64(hitWindow) <= 16 {
								policy = 1
							}
							if arm == 2 && bits.OnesCount64(repeatWindow) >= 24 && bits.OnesCount64(hitWindow) <= 8 {
								policy = 1
							}
							if policy != 0 {
								admissions++
							}
						}
						ma309InheritedPolicy.Store(policy)
						c.put(key(id), 0, payload)
					}
					phaseWrite[phase] += int(st.DiskWrites.Load() - beforeW)
				}
				ent, e := os.ReadDir(dir)
				if e != nil {
					t.Fatal(e)
				}
				var prior int
				for _, f := range ent {
					if strings.HasPrefix(f.Name(), "old-") {
						prior++
					}
				}
				fmt.Printf("MA311 %d %d %d misses=%v writes=%v ev=%d inherited=%d files=%d bytes=%d repeats=%d admissions=%d\n", capm, shape, arm, phaseMiss, phaseWrite, st.DiskEvictions.Load()-before, prior, len(ent), c.bytes(), repeats, admissions)
				c.close()
				if e := os.RemoveAll(dir); e != nil {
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
