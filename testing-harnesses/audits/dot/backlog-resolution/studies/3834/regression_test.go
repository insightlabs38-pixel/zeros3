package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"sort"
	"testing"
)

type domain3834 struct{ id, group string }

func placement3834(raw []byte, g protGeom, domains []domain3834, policy int) (map[int]string, int) {
	n := len(domains)
	start := int(binary.BigEndian.Uint64(raw[:8]) % uint64(n))
	ranked := make([]int, n)
	for i := range ranked {
		ranked[i] = i
	}
	if policy != 0 {
		score := make([][32]byte, n)
		for i, d := range domains {
			if policy == 1 {
				var a [36]byte
				copy(a[:32], raw)
				binary.BigEndian.PutUint32(a[32:], uint32(i))
				score[i] = sha256.Sum256(a[:])
			} else {
				b := append(bytes.Clone(raw), []byte(d.id)...)
				score[i] = sha256.Sum256(b)
			}
		}
		sort.Slice(ranked, func(i, j int) bool {
			a, b := ranked[i], ranked[j]
			if c := bytes.Compare(score[a][:], score[b][:]); c != 0 {
				return c < 0
			}
			if policy == 1 {
				return a < b
			}
			return domains[a].id < domains[b].id
		})
	}
	busy := map[int]bool{}
	loads := map[string]int{}
	out := map[int]string{}
	for j := range g.k + g.m {
		if g.colBytes(j) == 0 {
			continue
		}
		at := -1
		for t := range n {
			c := (start + j + t) % n
			if policy != 0 {
				c = ranked[t]
			}
			if !busy[c] && (at < 0 || loads[domains[c].group] < loads[domains[at].group]) {
				at = c
			}
		}
		if at < 0 {
			panic("insufficient test domains")
		}
		busy[at] = true
		loads[domains[at].group]++
		out[j] = domains[at].id
	}
	return out, protTolerates(loads, g.m)
}
func TestBacklogNativeStableDomainPlacement3834(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	base := "/workspace/scratch/59970b1bf780"
	var bodies [][]byte
	for _, name := range []string{base + "/zs-pq-wide-mixed3731/cols128-rg16-dict.parquet", base + "/zs-training3780-a/91-16/state.safetensors", base + "/zs-chain3789-a/cut15.sqlite", base + "/zs-dot.xdz0Ui/toolchain/go/bin/go"} {
		b, e := os.ReadFile(name)
		must(e)
		if len(b) < 128<<10 {
			t.Fatal("actual corpus")
		}
		t.Logf("actual %s sha=%x bytes=%d", filepath.Base(name), sha256.Sum256(b), len(b))
		bodies = append(bodies, b)
	}
	var items []packInfo
	for i := 0; i < 96; i++ {
		n := 1 + i%4
		p, e := s.newPackBuilder(tierHot, nil, n)
		must(e)
		for j := 0; j < n; j++ {
			b := bodies[(i+j)%len(bodies)]
			size := (16 << 10) << uint((i+j)%3)
			off := (i*9973 + j*31337) % (len(b) - size)
			v := b[off : off+size]
			p.Add(sha256.Sum256(v), v)
		}
		q, entries, e := p.Finish()
		must(e)
		info, e := s.publishPackExact(tierHot, q, entries, &p.sum)
		must(e)
		items = append(items, info)
	}
	for _, top := range []struct{ n, k, m, gs int }{{19, 4, 2, 1}, {24, 4, 2, 2}, {32, 6, 3, 2}} {
		ds := make([]domain3834, top.n)
		for i := range ds {
			ds[i] = domain3834{fmt.Sprintf("stable-test-domain-%02d", i), fmt.Sprint(i / top.gs)}
		}
		reverse := append([]domain3834(nil), ds...)
		for i, j := 0, len(reverse)-1; i < j; i, j = i+1, j-1 {
			reverse[i], reverse[j] = reverse[j], reverse[i]
		}
		shuffle := append([]domain3834(nil), ds...)
		rand.New(rand.NewSource(3834)).Shuffle(len(shuffle), func(i, j int) { shuffle[i], shuffle[j] = shuffle[j], shuffle[i] })
		rotate := append(append([]domain3834(nil), ds[5:]...), ds[:5]...)
		changed := func(g protGeom, a, b map[int]string) (int, int64) {
			n := 0
			var bytes int64
			for j, x := range a {
				if b[j] != x {
					n++
					bytes += g.colBytes(j)
				}
			}
			return n, bytes
		}
		for policy := 0; policy < 3; policy++ {
			var permutation, unused, removed, added int
			var permutationBytes, unusedBytes, removedBytes, addedBytes int64
			var columns int
			for _, info := range items {
				raw, e := hex.DecodeString(info.id)
				must(e)
				if len(raw) != 32 {
					t.Fatal("actual pack ID")
				}
				g := protGeom{k: top.k, m: top.m, slice: protPage, size: info.size}
				a, tol := placement3834(raw, g, ds, policy)
				_, stockTol := placement3834(raw, g, ds, 0)
				if tol != stockTol {
					t.Fatal("group tolerance", top, policy, tol, stockTol)
				}
				columns += len(a)
				for _, other := range [][]domain3834{reverse, shuffle, rotate} {
					v, z := placement3834(raw, g, other, policy)
					if z != tol {
						t.Fatal("equivalent topology tolerance")
					}
					n, b := changed(g, a, v)
					permutation += n
					permutationBytes += b
					if policy == 2 && n != 0 {
						t.Fatal("stable permutation")
					}
				}
				used := map[string]bool{}
				for _, d := range a {
					used[d] = true
				}
				un, sel := -1, -1
				for i, d := range ds {
					if un < 0 && !used[d.id] {
						un = i
					}
					if sel < 0 && used[d.id] {
						sel = i
					}
				}
				if un < 0 || sel < 0 {
					t.Fatal("nonvacuous domain geometry")
				}
				remove := func(i int) []domain3834 { return append(append([]domain3834(nil), ds[:i]...), ds[i+1:]...) }
				v, _ := placement3834(raw, g, remove(un), policy)
				n, b := changed(g, a, v)
				unused += n
				unusedBytes += b
				if policy == 2 && n != 0 {
					t.Fatal("stable unused removal")
				}
				v, _ = placement3834(raw, g, remove(sel), policy)
				n, b = changed(g, a, v)
				removed += n
				removedBytes += b
				extra := append(append([]domain3834(nil), ds...), domain3834{"stable-test-domain-extra", "extra-group"})
				v, _ = placement3834(raw, g, extra, policy)
				n, b = changed(g, a, v)
				added += n
				addedBytes += b
			}
			t.Logf("actual pack identities=%d domains=%d k=%d m=%d policy=%d assigned=%d permutation changed=%d bytes=%d unused removal=%d/%d selected removal=%d/%d addition=%d/%d", len(items), top.n, top.k, top.m, policy, columns, permutation, permutationBytes, unused, unusedBytes, removed, removedBytes, added, addedBytes)
		}
	}
}
