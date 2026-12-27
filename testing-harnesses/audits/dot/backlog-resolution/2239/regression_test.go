package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"maps"
	"math/bits"
	"os"
	"slices"
	"testing"
)

type dig2239 = [32]byte
type chunk2239 struct {
	id   dig2239
	data []byte
}
type cohort2239 struct {
	id       dig2239
	members  []dig2239
	parity   [2]dig2239
	max      int
	metadata int
}

func mul2239(a, b byte) byte {
	var out byte
	for b != 0 {
		if b&1 != 0 {
			out ^= a
		}
		hi := a & 128
		a <<= 1
		if hi != 0 {
			a ^= 0x1d
		}
		b >>= 1
	}
	return out
}

var gf2239 = func() (table [256][256]byte) {
	for a := range 256 {
		for b := range 256 {
			table[a][b] = mul2239(byte(a), byte(b))
		}
	}
	return
}()

func inv2239(a byte) byte {
	for i := 1; i < 256; i++ {
		if mul2239(a, byte(i)) == 1 {
			return byte(i)
		}
	}
	return 0
}
func role2239(role int, p []byte) dig2239 {
	h := sha256.New()
	h.Write([]byte{0x71, byte(role)})
	h.Write(p)
	return dig2239(h.Sum(nil))
}
func cohortKey2239(ids []dig2239) dig2239 {
	h := sha256.New()
	h.Write([]byte{0x72, byte(len(ids))})
	for _, id := range ids {
		h.Write(id[:])
	}
	return dig2239(h.Sum(nil))
}
func group2239(ids []dig2239, data map[dig2239][]byte) [][]dig2239 {
	ids = slices.Clone(ids)
	slices.SortFunc(ids, func(a, b dig2239) int {
		if x, y := bits.Len(uint(len(data[a])-1)), bits.Len(uint(len(data[b])-1)); x != y {
			return x - y
		}
		return bytes.Compare(a[:], b[:])
	})
	var out [][]dig2239
	for len(ids) > 0 {
		k := 1
		bucket := bits.Len(uint(len(data[ids[0]]) - 1))
		for k < min(len(ids), 8) && bits.Len(uint(len(data[ids[k]])-1)) == bucket {
			k++
		}
		out = append(out, slices.Clone(ids[:k]))
		ids = ids[k:]
	}
	return out
}
func makeCohort2239(ids []dig2239, data map[dig2239][]byte, cache map[dig2239]cohort2239, parity map[dig2239]int) (cohort2239, int64, error) {
	id := cohortKey2239(ids)
	if c, ok := cache[id]; ok {
		return c, 0, nil
	}
	c := cohort2239{id: id, members: slices.Clone(ids), metadata: 32 + 4 + len(ids)*36 + 2*32}
	var n int64
	for _, d := range ids {
		b := data[d]
		if len(b) == 0 || sha256.Sum256(b) != d {
			return c, 0, fmt.Errorf("source exact")
		}
		c.max = max(c.max, len(b))
		n += int64(len(b))
	}
	p, q := make([]byte, c.max), make([]byte, c.max)
	for i, d := range ids {
		for j, v := range data[d] {
			p[j] ^= v
			q[j] ^= gf2239[byte(i+1)][v]
		}
	}
	c.parity = [2]dig2239{role2239(0, p), role2239(1, q)}
	for _, d := range c.parity {
		parity[d] = c.max
	}
	// Exact two-omission solve on actual independently identified chunks.
	if len(ids) > 1 {
		a, b := 0, len(ids)-1
		x, y := bytes.Clone(p), bytes.Clone(q)
		for i, d := range ids {
			if i == a || i == b {
				continue
			}
			for j, v := range data[d] {
				x[j] ^= v
				y[j] ^= gf2239[byte(i+1)][v]
			}
		}
		z, w := make([]byte, c.max), make([]byte, c.max)
		ia, ib := byte(a+1), byte(b+1)
		den := inv2239(ia ^ ib)
		for j, v := range x {
			z[j] = gf2239[y[j]^gf2239[ib][v]][den]
			w[j] = v ^ z[j]
		}
		if sha256.Sum256(z[:len(data[ids[a]])]) != ids[a] || sha256.Sum256(w[:len(data[ids[b]])]) != ids[b] {
			return c, 0, fmt.Errorf("dual recovery")
		}
	}
	cache[id] = c
	return c, n, nil
}

func TestBacklogRetentionAwareCohorts2239(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	for _, p := range []string{"/tmp/zs-base223/zeros3.go", "/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/pkg/tool/linux_amd64/compile"} {
		body, e := os.ReadFile(p)
		must(e)
		h, e := s.VolumeCreate(32<<20, VolumeGeometry{Block: 4096, Fanout: 64})
		must(e)
		w, e := s.VolumeOpenWriter(h.Volume, h.Gen)
		must(e)
		for i := 0; i < 128; i++ {
			off := (i % 128) * 65536
			_, e = w.WriteAt(body[off:off+65536], int64(i*192)<<10)
			must(e)
		}
		h, e = w.Commit()
		must(e)
		must(w.Close())
		data := map[dig2239][]byte{}
		var inventories []map[dig2239]bool
		for gen := 0; gen < 12; gen++ {
			if gen > 0 {
				w, e := s.VolumeOpenWriter(h.Volume, h.Gen)
				must(e)
				if gen%3 == 0 {
					// Replace large contiguous regions using new genuine source positions.
					for i := 0; i < 32; i++ {
						at := int64((i+gen*7)%128*192) << 10
						off := ((i + gen*13) * 65536) % (len(body) - 65536)
						_, e = w.WriteAt(body[off:off+65536], at)
						must(e)
					}
				} else {
					for i := 0; i < 64; i++ {
						b := int64((i*117 + gen*17) % 8192)
						off := ((i + gen*77) * 4096) % (len(body) - 4096)
						_, e = w.WriteAt(body[off:off+4096], b*4096)
						must(e)
					}
				}
				h, e = w.Commit()
				must(e)
				must(w.Close())
			}
			r, e := s.VolumeOpenReader(h.Volume, h.Gen)
			must(e)
			rows, e := r.view.rows(0, r.root.geo.blocks(r.root.Size))
			must(e)
			live := map[dig2239]bool{}
			for _, x := range rows {
				if x.kind != volData {
					continue
				}
				live[x.sum] = true
				if b := data[x.sum]; b != nil {
					if len(b) != int(x.clen) {
						t.Fatal("length")
					}
					continue
				}
				b, e := s.casRead(x.sum)
				must(e)
				if len(b) != int(x.clen) || sha256.Sum256(b) != x.sum {
					t.Fatal("actual chunk")
				}
				data[x.sum] = b
			}
			inventories = append(inventories, live)
			must(r.Close())
		}
		// Exact active footprint by content identities; metadata and extra live pins separate.
		cost := func(active map[dig2239]cohort2239, par map[dig2239]int, live map[dig2239]bool) (extra, pbytes, meta int64) {
			need := map[dig2239]bool{}
			ps := map[dig2239]bool{}
			for _, c := range active {
				meta += int64(c.metadata)
				for _, d := range c.members {
					need[d] = true
				}
				for _, d := range c.parity {
					ps[d] = true
				}
			}
			for d := range live {
				if !need[d] {
					t.Fatal("uncovered actual root")
				}
			}
			for d := range need {
				if !live[d] {
					extra += int64(len(data[d]))
				}
			}
			for d := range ps {
				pbytes += int64(par[d])
			}
			return
		}
		for _, window := range []int{1, 2, 4, 8} {
			for _, policy := range []int{0, 25, 50, 75, 100} {
				// 0=full fresh retained union,100=sealed no recode; mid policies
				// propose a re-cohort only after measurable dead data fraction.
				active := map[dig2239]cohort2239{}
				par := map[dig2239]int{}
				var cumulative, trialTotal, savedTotal int64
				for gen := range inventories {
					live := map[dig2239]bool{}
					for i := max(0, gen-window+1); i <= gen; i++ {
						for id := range inventories[i] {
							live[id] = true
						}
					}
					for id, c := range active {
						keep := false
						for _, d := range c.members {
							if live[d] {
								keep = true
								break
							}
						}
						if !keep {
							delete(active, id)
						}
					}
					var prior map[dig2239]cohort2239
					if policy == 0 {
						prior = active
						active = map[dig2239]cohort2239{}
					}
					covered := map[dig2239]bool{}
					for _, c := range active {
						for _, d := range c.members {
							covered[d] = true
						}
					}
					var missing []dig2239
					for d := range live {
						if !covered[d] {
							missing = append(missing, d)
						}
					}
					var reads int64
					for _, g := range group2239(missing, data) {
						cache := active
						if prior != nil {
							cache = prior
						}
						c, n, e := makeCohort2239(g, data, cache, par)
						must(e)
						active[c.id] = c
						reads += n
					}
					cumulative += reads
					extra, pbytes, meta := cost(active, par, live)
					if policy > 0 && policy < 100 {
						proposed := maps.Clone(active)
						pmap := maps.Clone(par)
						var survivors []dig2239
						for id, c := range active {
							var total, dead int64
							for _, d := range c.members {
								n := int64(len(data[d]))
								total += n
								if !live[d] {
									dead += n
								}
							}
							if dead > 0 && 100*dead >= int64(policy)*total {
								delete(proposed, id)
								for _, d := range c.members {
									if live[d] {
										survivors = append(survivors, d)
									}
								}
							}
						}
						var trial int64
						for _, g := range group2239(survivors, data) {
							_, n, e := makeCohort2239(g, data, proposed, pmap)
							must(e)
							trial += n
						}
						trialTotal += trial
						nx, np, nm := cost(proposed, pmap, live)
						if nx+np+nm < extra+pbytes+meta {
							savedTotal += extra + pbytes + meta - nx - np - nm
							active, par = proposed, pmap
							extra, pbytes, meta = nx, np, nm
							cumulative += trial
						}
					}
					var liveBytes int64
					for d := range live {
						liveBytes += int64(len(data[d]))
					}
					t.Logf("actual family=%s window=%d policy=%d gen=%d live=%d extra=%d parity=%d meta=%d cohorts=%d reads=%d all_trial=%d immediate_saved=%d", p, window, policy, gen, liveBytes, extra, pbytes, meta, len(active), cumulative, trialTotal, savedTotal)
				}
			}
		}
	}
	deep, e := s.Verify(true)
	must(e)
	if !deep.OK() {
		t.Fatal(deep.Issues)
	}
}
