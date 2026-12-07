package main

import (
	"cmp"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"syscall"
	"testing"
)

type ma399Frame struct {
	name   string
	digest [32]byte
	bytes  int
	disk   int64
	born   int
}

func ma399Price(all []ma399Frame, live map[int]bool, byAge bool, cap int) (allDisk, keptDisk, garbage int64, units, released int) {
	ord := make([]int, len(all))
	for i := range ord {
		ord[i] = i
	}
	slices.SortStableFunc(ord, func(a, b int) int {
		if all[a].name[0] != all[b].name[0] {
			return cmp.Compare(all[a].name[0], all[b].name[0])
		}
		if byAge {
			return cmp.Compare(all[a].born, all[b].born)
		}
		return 0
	})
	var used, dead int64
	var have bool
	closeUnit := func() {
		if used == 0 {
			return
		}
		charge := (used + 4095) &^ 4095
		allDisk += charge
		units++
		if have {
			keptDisk += charge
			garbage += dead
		} else {
			released++
		}
		used, dead, have = 0, 0, false
	}
	for i, k := range ord {
		v := all[k]
		n := int64(v.bytes) + packRecordBytes
		if i > 0 {
			prev := all[ord[i-1]]
			if v.name[0] != prev.name[0] || byAge && v.born != prev.born || cap > 0 && used+n > int64(cap) {
				closeUnit()
			}
		}
		if used == 0 {
			used = packFixedBytes
		}
		used += n
		if live[k] {
			have = true
		} else {
			dead += n
		}
	}
	closeUnit()
	return
}

func TestMA399CacheCohorts(t *testing.T) {
	for _, broad := range []bool{false, true} {
		t.Run(fmt.Sprint(broad), func(t *testing.T) {
			lab := df24Lab(t)
			if broad {
				for j := range 10 {
					key := fmt.Sprintf("family-%03d", j)
					x := b5Text(uint64(399+j), 98<<10)
					lab.put(key, x)
					lab.put(key, b5Mutate(x, uint64(3990+j), 10))
				}
				lab.reclaim()
			}
			var all []ma399Frame
			seen := map[string]int{}
			for pass := range 5 {
				pol := OptimizePolicy{}
				switch pass {
				case 1:
					pol.Discovery = "sketch"
				case 2:
					lab.put("new-edited", b5Mutate(b5Text(241, 300<<10), 3999, 12))
					lab.reclaim()
				case 4:
					pol.Locality = []int{0, 64}
				}
				g := df24Graph(t, lab.s, pol)
				files, e := os.ReadDir(g.pc.dir)
				if e != nil {
					t.Fatal(e)
				}
				now := map[string]int{}
				for _, entry := range files {
					name := entry.Name()
					if len(name) != 65 {
						continue
					}
					p := filepath.Join(g.pc.dir, name)
					b, e := os.ReadFile(p)
					if e != nil {
						t.Fatal(e)
					}
					k, e := decodeHexSHA256(name[1:])
					if e != nil {
						t.Fatal(e)
					}
					if _, ok := rgPlanCacheOpen(b, name[0], k); !ok {
						t.Fatal("incomplete native frame")
					}
					digest := sha256.Sum256(b)
					tag := name + string(digest[:])
					idx, ok := seen[tag]
					if !ok {
						fi, e := os.Stat(p)
						if e != nil {
							t.Fatal(e)
						}
						idx = len(all)
						seen[tag] = idx
						all = append(all, ma399Frame{name, digest, len(b), fi.Sys().(*syscall.Stat_t).Blocks * 512, pass})
					}
					now[name] = idx
				}
				live := map[int]bool{}
				var looseAll, looseKeep int64
				for name, i := range now {
					looseAll += all[i].disk
					if g.pc.used[name] {
						live[i] = true
						looseKeep += all[i].disk
					}
				}
				if len(live) == 0 {
					t.Fatal("no actual cache entries used")
				}
				for _, age := range []bool{false, true} {
					for _, limit := range []int{0, 64 << 10, 256 << 10} {
						allDisk, kept, dead, units, dropped := ma399Price(all, live, age, limit)
						if kept > allDisk || dropped > units {
							t.Fatal("invalid simulated storage")
						}
						t.Logf("MA399 broad %t pass %d age %t cap %d unique_frames %d live %d loose_all %d loose_keep %d pack_all %d pack_keep %d pinned_dead %d units %d droppable %d",
							broad, pass, age, limit, len(all), len(live), looseAll, looseKeep, allDisk, kept, dead, units, dropped)
					}
				}
			}
		})
	}
}
