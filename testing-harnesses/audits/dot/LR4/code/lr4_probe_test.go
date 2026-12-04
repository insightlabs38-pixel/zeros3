//go:build linux

package main

import (
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
)

func lr4Paths(tb testing.TB) []string {
	tb.Helper()
	p := make([]string, 256)
	root := tb.TempDir()
	for i := range p {
		p[i] = filepath.Join(root, fmt.Sprintf("%d.pack", i))
		if err := os.WriteFile(p[i], []byte{byte(i)}, 0600); err != nil {
			tb.Fatal(err)
		}
	}
	return p
}

func lr4Trace(mode string, seed uint64) []int {
	r := rand.New(rand.NewPCG(seed, seed+1))
	z := rand.NewZipf(r, 1.16, 1, 255)
	seq := make([]int, 32768)
	scan := 0
	for k := range seq {
		switch mode {
		case "hot":
			seq[k] = r.IntN(12)
		case "zipf":
			seq[k] = int(z.Uint64())
		case "scans":
			if k%512 >= 320 {
				seq[k] = 32 + scan%224
				scan++
			} else {
				seq[k] = r.IntN(20)
			}
		case "shift": // held-out disjoint cohorts, with phase changes and a colder tail
			if k%9 == 0 {
				seq[k] = r.IntN(256)
			} else {
				seq[k] = ((k/2048)%8)*24 + r.IntN(24)
			}
		case "rotate": // hit-friendly progression with causal temporal locality
			if k%20 == 0 {
				scan++
			}
			seq[k] = (scan + r.IntN(12)) % 256
		default:
			panic(mode)
		}
	}
	return seq
}

func lr4Read(c *packFDCache, path string, k int) error {
	d, err := c.get(path)
	if err != nil {
		return err
	}
	defer c.put(d)
	var p [1]byte
	if _, err := d.f.ReadAt(p[:], 0); err != nil {
		return err
	}
	if p[0] != byte(k) {
		return fmt.Errorf("wrong file: %d instead of %d", p[0], k)
	}
	return nil
}

func TestLR4CacheWorkloads(t *testing.T) {
	p := lr4Paths(t)
	for _, mode := range []string{"hot", "zipf", "scans", "shift", "rotate"} {
		for _, cap := range []int{16, 32, 64} {
			for policy := range uint8(3) {
				c := &packFDCache{probePolicy: policy}
				c.mu.Lock()
				c.initLocked()
				c.max = cap
				c.mu.Unlock()
				seq := lr4Trace(mode, 214)
				for j, k := range seq {
					if err := lr4Read(c, p[k], k); err != nil {
						t.Fatal(err)
					}
					if j%1024 == 0 && c.size() > cap {
						t.Fatal("unleased cache exceeds limit")
					}
				}
				t.Logf("PANEL %s cap=%d policy=%d ops=%d opens=%d", mode, cap, policy, len(seq), c.opens.Load())
				c.close()
				if c.size() != 0 {
					t.Fatal("cache not drained")
				}
			}
		}
	}
}

func TestLR4HeldDescriptors(t *testing.T) {
	p := lr4Paths(t)
	for policy := range uint8(3) {
		c := &packFDCache{probePolicy: policy}
		c.mu.Lock()
		c.initLocked()
		c.max = 3
		c.mu.Unlock()
		held, err := c.get(p[0])
		if err != nil {
			t.Fatal(err)
		}
		var wg sync.WaitGroup
		for k := 1; k <= 8; k++ {
			wg.Go(func() {
				for i := range 700 {
					if i%21 == 0 {
						c.evict(p[0])
					}
					if i%61 == 0 {
						c.purge()
					}
					id := (k + 7*i) & 255
					if err := lr4Read(c, p[id], id); err != nil {
						t.Error(err)
						return
					}
				}
			})
		}
		wg.Wait()
		if b, err := fb03ReadByte(held); err != nil || b != 0 {
			t.Fatal(b, err)
		}
		c.put(held)
		if _, err := held.f.Stat(); err == nil {
			t.Fatal("evicted descriptor should close after last release")
		}
		c.close()
	}
}

func BenchmarkLR4Cache(b *testing.B) {
	p := lr4Paths(b)
	for _, mode := range []string{"hot", "zipf", "scans", "shift", "rotate"} {
		seq := lr4Trace(mode, 214)
		cases := []uint8{0, 1, 2}
		if os.Getenv("LR4_REVERSE") == "1" {
			cases = []uint8{2, 1, 0}
		}
		for _, policy := range cases {
			b.Run(fmt.Sprintf("%s/policy-%d", mode, policy), func(b *testing.B) {
				c := &packFDCache{probePolicy: policy}
				defer c.close()
				c.mu.Lock()
				c.initLocked()
				c.max = 32
				c.mu.Unlock()
				for _, k := range seq[:1024] {
					if err := lr4Read(c, p[k], k); err != nil {
						b.Fatal(err)
					}
				}
				initial := c.opens.Load()
				b.ReportAllocs()
				b.ResetTimer()
				var worker atomic.Uint64
				b.RunParallel(func(pb *testing.PB) {
					i := int(worker.Add(1)-1) * 2131
					for pb.Next() {
						k := seq[i&(len(seq)-1)]
						i++
						if err := lr4Read(c, p[k], k); err != nil {
							b.Error(err)
							return
						}
					}
				})
				b.StopTimer()
				b.ReportMetric(float64(c.opens.Load()-initial)/float64(b.N), "opens/op")
			})
		}
	}
}
