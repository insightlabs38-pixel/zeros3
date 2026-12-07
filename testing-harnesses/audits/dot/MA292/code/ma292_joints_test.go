package main

import (
	"bytes"
	"fmt"
	"math/rand/v2"
	"runtime"
	"slices"
	"sort"
	"testing"
	"time"
)

func reverseOrder292(a, b []byte) int {
	n := min(len(a), len(b))
	for i := 0; i < n; i++ {
		ai, bi := a[len(a)-i-1], b[len(b)-i-1]
		if ai < bi {
			return -1
		}
		if ai > bi {
			return 1
		}
	}
	return len(a) - len(b)
}
func prefixRelation292(a, b []byte, suffix bool) int {
	if suffix {
		return reverseOrder292(a[max(0, len(a)-len(b)):], b)
	}
	return bytes.Compare(a[:min(len(a), len(b))], b)
}

type endQuery292 struct {
	key    [ctxCoverWindow - 1]byte
	length uint8
	suffix bool
}

func coverJoints292(c *ctxCover, mode int) bool {
	if mode == 0 {
		return c.complete()
	}
	if c == nil {
		return true
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.left == 0 {
		return true
	}
	var spans [][2]int
	for i := 0; i < len(c.ctx); {
		if c.byte[i] {
			i++
			continue
		}
		j := i + 1
		for j < len(c.ctx) && !c.byte[j] {
			j++
		}
		if j-i > 2*(c.w-1) {
			return false
		}
		spans = append(spans, [2]int{i, j})
		i = j
	}
	var heads, tails [][]byte
	if mode == 2 && len(spans) >= 4 && len(c.heads) >= 128 {
		heads = slices.Clone(c.heads)
		tails = slices.Clone(c.tails)
		slices.SortFunc(heads, bytes.Compare)
		slices.SortFunc(tails, reverseOrder292)
	}
	var memo map[endQuery292]bool
	if mode == 1 {
		memo = make(map[endQuery292]bool)
	}
	present := func(ends [][]byte, query []byte, suffix bool) bool {
		if len(query) == 0 {
			return true
		}
		if heads != nil {
			if suffix {
				ends = tails
			} else {
				ends = heads
			}
			i := sort.Search(len(ends), func(i int) bool { return prefixRelation292(ends[i], query, suffix) >= 0 })
			return i < len(ends) && prefixRelation292(ends[i], query, suffix) == 0
		}
		var key endQuery292
		if memo != nil {
			key.length = uint8(len(query))
			key.suffix = suffix
			copy(key.key[:], query)
			if hit, ok := memo[key]; ok {
				return hit
			}
		}
		for _, x := range ends {
			if suffix && bytes.HasSuffix(x, query) || !suffix && bytes.HasPrefix(x, query) {
				if memo != nil {
					memo[key] = true
				}
				return true
			}
		}
		if memo != nil {
			memo[key] = false
		}
		return false
	}
	for _, r := range spans {
		ok := false
		for p := r[0]; p <= r[1] && !ok; p++ {
			ok = p-r[0] < c.w && r[1]-p < c.w && present(c.tails, c.ctx[r[0]:p], true) && present(c.heads, c.ctx[p:r[1]], false)
		}
		if !ok {
			return false
		}
	}
	return true
}
func ctxFixture292(rng *rand.Rand, n, ngaps, kind int) *ctxCover {
	original := make([]byte, ngaps*65+64)
	c := &ctxCover{ctx: original, w: 16, byte: make([]bool, len(original))}
	for i := range c.byte {
		c.byte[i] = true
		c.ctx[i] = byte(rng.Uint32())
	}
	for range n {
		h, t := make([]byte, 15), make([]byte, 15)
		for j := range h {
			h[j] = byte(rng.Uint32())
			t[j] = byte(rng.Uint32())
		}
		c.heads = append(c.heads, h)
		c.tails = append(c.tails, t)
	}
	for g := range ngaps {
		a := g*65 + 24
		idx := n - 1 - g%n
		if kind == 1 {
			idx = g % n
		}
		for j := a; j < a+22; j++ {
			c.left++
			c.byte[j] = false
		}
		copy(c.ctx[a:a+11], c.tails[idx][4:])
		copy(c.ctx[a+11:a+22], c.heads[idx][:11])
		if kind == 2 && g == ngaps-1 {
			c.ctx[a+15] ^= 21
		}
	}
	return c
}
func TestMA292JointCompletionTradeoff(t *testing.T) {
	rng := rand.New(rand.NewPCG(292, 74))
	for range 320 {
		c := ctxFixture292(rng, 10+rng.IntN(192), 1+rng.IntN(14), rng.IntN(3))
		ref := coverJoints292(c, 0)
		for m := 1; m < 3; m++ {
			if coverJoints292(c, m) != ref {
				t.Fatal("completion differs", m)
			}
		}
	}
	if testing.Short() {
		return
	}
	for _, n := range []int{32, 128, 2048} {
		for _, gaps := range []int{1, 8, 36} {
			for shape := 0; shape < 3; shape++ {
				c := ctxFixture292(rng, n, gaps, shape)
				want := coverJoints292(c, 0)
				for round := 0; round < 6; round++ {
					for i := range 4 {
						arm := (round + i) % 4
						mode := arm
						if mode == 3 {
							mode = 0
						}
						runtime.GC()
						var a, b runtime.MemStats
						runtime.ReadMemStats(&a)
						start := time.Now()
						count := max(8, min(256, 8000/n))
						for range count {
							if coverJoints292(c, mode) != want {
								t.Fatal("decision", n, gaps, shape, arm)
							}
						}
						ns := time.Since(start).Nanoseconds()
						runtime.ReadMemStats(&b)
						fmt.Printf("MA292 %d %d %d %d %d %d %d %d\n", n, gaps, shape, round, arm, count, b.TotalAlloc-a.TotalAlloc, ns)
					}
				}
			}
		}
	}
}

func TestMA292FedJointCases(t *testing.T) {
	rng := rand.New(rand.NewPCG(292, 4222))
	for _, n := range []int{128, 512, 2048} {
		records := make([][]byte, n)
		for i := range records {
			b := make([]byte, 173+(i%7)*17)
			for j := range b {
				b[j] = byte(rng.Uint32())
			}
			records[i] = b
		}
		for _, joints := range []int{1, 8, 36} {
			var data []byte
			for i := range joints {
				x, y, a := records[n-1-i%123], records[n-2-i%127], records[i%122]
				data = append(data, a[35:51]...)
				data = append(data, x[len(x)-15:]...)
				data = append(data, y[:15]...)
			}
			data = append(data, records[0][35:51]...)
			for _, bad := range []bool{false, true} {
				variant := slices.Clone(data)
				if bad {
					variant[len(variant)-20] ^= 117
				}
				c := newCtxCover(variant)
				for _, x := range records {
					c.feed(x)
				}
				if c.left < joints*18 || c.complete() == bad || coverJoints292(c, 1) == bad || coverJoints292(c, 2) == bad {
					t.Fatal("native feed/joint proof", n, joints, bad, c.left)
				}
				for r := range 6 {
					for q := range 4 {
						arm := (r + q) % 4
						mode := arm
						if mode == 3 {
							mode = 0
						}
						start := time.Now()
						for range 30 {
							if coverJoints292(c, mode) == bad {
								t.Fatal("exact joint mismatch")
							}
						}
						fmt.Printf("MA292FED %d %d %t %d %d %d %d\n", n, joints, bad, c.left, r, arm, time.Since(start).Nanoseconds())
					}
				}
			}
		}
	}
}
