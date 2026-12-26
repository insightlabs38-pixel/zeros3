package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"maps"
	"math/bits"
	"os"
	"slices"
	"testing"
)

type dig1747 = [32]byte
type chunk1747 struct {
	id   dig1747
	data []byte
}
type cohort1747 struct {
	id       dig1747
	members  []dig1747
	parity   [2]dig1747
	max      int
	metadata int
}

func mul1747(a, b byte) byte {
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
func inv1747(a byte) byte {
	for i := 1; i < 256; i++ {
		if mul1747(a, byte(i)) == 1 {
			return byte(i)
		}
	}
	return 0
}
func role1747(role int, p []byte) dig1747 {
	h := sha256.New()
	h.Write([]byte{0x71, byte(role)})
	h.Write(p)
	return dig1747(h.Sum(nil))
}
func cohortKey1747(ids []dig1747) dig1747 {
	h := sha256.New()
	h.Write([]byte{0x72, byte(len(ids))})
	for _, id := range ids {
		h.Write(id[:])
	}
	return dig1747(h.Sum(nil))
}
func group1747(ids []dig1747, data map[dig1747][]byte) [][]dig1747 {
	ids = slices.Clone(ids)
	slices.SortFunc(ids, func(a, b dig1747) int {
		if x, y := bits.Len(uint(len(data[a])-1)), bits.Len(uint(len(data[b])-1)); x != y {
			return x - y
		}
		return bytes.Compare(a[:], b[:])
	})
	var out [][]dig1747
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
func makeCohort1747(ids []dig1747, data map[dig1747][]byte, cache map[dig1747]cohort1747, parity map[dig1747]int) (cohort1747, int64, error) {
	id := cohortKey1747(ids)
	if c, ok := cache[id]; ok {
		return c, 0, nil
	}
	c := cohort1747{id: id, members: slices.Clone(ids), metadata: 32 + 4 + len(ids)*36 + 2*32}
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
			q[j] ^= mul1747(byte(i+1), v)
		}
	}
	c.parity = [2]dig1747{role1747(0, p), role1747(1, q)}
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
				y[j] ^= mul1747(byte(i+1), v)
			}
		}
		z, w := make([]byte, c.max), make([]byte, c.max)
		ia, ib := byte(a+1), byte(b+1)
		den := inv1747(ia ^ ib)
		for j, v := range x {
			z[j] = mul1747(y[j]^mul1747(ib, v), den)
			w[j] = v ^ z[j]
		}
		if sha256.Sum256(z[:len(data[ids[a]])]) != ids[a] || sha256.Sum256(w[:len(data[ids[b]])]) != ids[b] {
			return c, 0, fmt.Errorf("dual recovery")
		}
	}
	cache[id] = c
	return c, n, nil
}
func TestBacklogNativeVolumeCASParityCohorts1747(t *testing.T) {
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	s, e := OpenStore(t.TempDir())
	ok(e)
	defer s.Close()
	src, e := os.ReadFile("/tmp/zs-base207/zeros3.go")
	ok(e)
	elf, e := os.ReadFile(os.Getenv("ZEROS3_1747_ELF"))
	ok(e)
	for _, fixture := range []struct {
		name string
		body []byte
	}{{"source", src}, {"elf", elf}} {
		h, e := s.VolumeCreate(32<<20, VolumeGeometry{Block: 4096, Fanout: 64})
		ok(e)
		w, e := s.VolumeOpenWriter(h.Volume, h.Gen)
		ok(e)
		for i := range 128 {
			off := (i % 96) * 65536
			_, e = w.WriteAt(fixture.body[off:off+65536], int64(i*192)<<10)
			ok(e)
		}
		h, e = w.Commit()
		ok(e)
		ok(w.Close())
		data := map[dig1747][]byte{}
		var inventories []map[dig1747]bool
		for gen := range 8 {
			if gen > 0 {
				w, e = s.VolumeOpenWriter(h.Volume, h.Gen)
				ok(e)
				for i := range 64 {
					b := int64((i*117 + gen*17) % 8192)
					off := ((i + gen*77) % 1024) * 4096
					_, e = w.WriteAt(fixture.body[off:off+4096], b*4096)
					ok(e)
				}
				h, e = w.Commit()
				ok(e)
				ok(w.Close())
			}
			r, e := s.VolumeOpenReader(h.Volume, h.Gen)
			ok(e)
			rows, e := r.view.rows(0, r.root.geo.blocks(r.root.Size))
			ok(e)
			live := map[dig1747]bool{}
			for _, x := range rows {
				if x.kind != volData {
					continue
				}
				live[x.sum] = true
				if old := data[x.sum]; old != nil {
					if len(old) != int(x.clen) {
						t.Fatal("length")
					}
					continue
				}
				b, e := s.casRead(x.sum)
				ok(e)
				if len(b) != int(x.clen) || sha256.Sum256(b) != x.sum {
					t.Fatal("native chunk")
				}
				data[x.sum] = b
			}
			inventories = append(inventories, live)
			ok(r.Close())
		}
		for _, mode := range []string{"fresh", "sealed"} {
			cache := map[dig1747]cohort1747{}
			parity := map[dig1747]int{}
			owner := map[dig1747]dig1747{}
			var genGroups []map[dig1747]bool
			var readTotal int64
			for gen, live := range inventories {
				ids := slices.Collect(maps.Keys(live))
				if mode == "sealed" {
					ids = slices.DeleteFunc(ids, func(d dig1747) bool { _, ok := owner[d]; return ok })
				}
				groups := map[dig1747]bool{}
				var read int64
				for _, g := range group1747(ids, data) {
					c, n, e := makeCohort1747(g, data, cache, parity)
					ok(e)
					read += n
					groups[c.id] = true
					if mode == "sealed" {
						for _, d := range g {
							owner[d] = c.id
						}
					}
				}
				if mode == "sealed" {
					for d := range live {
						groups[owner[d]] = true
					}
				}
				readTotal += read
				genGroups = append(genGroups, groups)
				for _, window := range []int{1, 2, 4, 8} {
					liveUnion := map[dig1747]bool{}
					groupUnion := map[dig1747]bool{}
					for i := max(0, gen-window+1); i <= gen; i++ {
						for d := range inventories[i] {
							liveUnion[d] = true
						}
						for g := range genGroups[i] {
							groupUnion[g] = true
						}
					}
					need := map[dig1747]bool{}
					par := map[dig1747]bool{}
					var logicalParity, metadata, liveBytes, extraBytes, parBytes int64
					for id := range groupUnion {
						c := cache[id]
						metadata += int64(c.metadata)
						logicalParity += int64(2 * c.max)
						for _, d := range c.members {
							need[d] = true
						}
						for _, p := range c.parity {
							par[p] = true
						}
					}
					for d := range liveUnion {
						if !need[d] {
							t.Fatal("unprotected root")
						}
						liveBytes += int64(len(data[d]))
					}
					for d := range need {
						if !liveUnion[d] {
							extraBytes += int64(len(data[d]))
						}
					}
					for p := range par {
						parBytes += int64(parity[p])
					}
					t.Logf("cohort1747 family=%s mode=%s generation=%d window=%d live_chunks=%d cohorts=%d live_bytes=%d extra_data=%d logical_parity=%d reusable_parity=%d descriptor=%d gen_encode_reads=%d cumulative_encode_reads=%d", fixture.name, mode, gen, window, len(liveUnion), len(groupUnion), liveBytes, extraBytes, logicalParity, parBytes, metadata, read, readTotal)
				}
			}
		}
		// Separate online window simulation: if no retained root references a
		// cohort, reclaim it and discard its membership mapping. Reappearing
		// chunks are grouped from the then-retained inventory, not hindsight.
		for _, window := range []int{1, 2, 4} {
			active := map[dig1747]cohort1747{}
			owner := map[dig1747]dig1747{}
			parity := map[dig1747]int{}
			var cumulative int64
			for gen := range inventories {
				live := map[dig1747]bool{}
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
						for _, d := range c.members {
							delete(owner, d)
						}
					}
				}
				var missing []dig1747
				for d := range live {
					if _, ok := owner[d]; !ok {
						missing = append(missing, d)
					}
				}
				var reads int64
				for _, g := range group1747(missing, data) {
					c, n, e := makeCohort1747(g, data, active, parity)
					ok(e)
					reads += n
					for _, d := range c.members {
						owner[d] = c.id
					}
				}
				cumulative += reads
				need := map[dig1747]bool{}
				par := map[dig1747]bool{}
				var metadata, extra, parBytes, liveBytes int64
				for _, c := range active {
					metadata += int64(c.metadata)
					for _, d := range c.members {
						need[d] = true
					}
					for _, p := range c.parity {
						par[p] = true
					}
				}
				for d := range live {
					if !need[d] {
						t.Fatal("online window lost coverage")
					}
					liveBytes += int64(len(data[d]))
				}
				for d := range need {
					if !live[d] {
						extra += int64(len(data[d]))
					}
				}
				for p := range par {
					parBytes += int64(parity[p])
				}
				t.Logf("cohort1747 family=%s mode=online-sealed generation=%d window=%d live_bytes=%d extra_data=%d reusable_parity=%d descriptor=%d gen_encode_reads=%d cumulative_encode_reads=%d", fixture.name, gen, window, liveBytes, extra, parBytes, metadata, reads, cumulative)
			}
		}
	}
	v, e := s.Verify(true)
	ok(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
}
