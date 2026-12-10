package main

import (
	"bytes"
	"container/list"
	"encoding/binary"
	"math/rand"
	"runtime"
	"slices"
	"sync"
	"syscall"
	"testing"
	"time"
)

type cache interface {
	get(nsPageKey) []byte
	put(nsPageKey, []byte)
}

func keys(n int, same bool) []nsPageKey {
	c := &nsPageCache{}
	target := c.shard(nsPageKey{})
	var out []nsPageKey
	for i := 0; len(out) < n; i++ {
		k := nsPageKey{gen: uint64(i % 5), page: uint32(i), hist: i%2 == 0}
		if !same || c.shard(k) == target {
			out = append(out, k)
		}
	}
	return out
}
func ord(l *list.List) []nsPageKey {
	var q []nsPageKey
	for x := l.Front(); x != nil; x = x.Next() {
		q = append(q, x.Value.(*nsCacheEntry).key)
	}
	return q
}
func TestMA732Exact(t *testing.T) {
	ks := keys(256, true)
	for _, limit := range []int64{0, 1, 31, 64, 256, 4096} {
		a, b := &nsPageCache{limit: limit}, &ma732Cache{limit: limit}
		rng := rand.New(rand.NewSource(731))
		for i := range 15000 {
			k := ks[rng.Intn(len(ks))]
			if rng.Intn(3) == 0 {
				x, y := a.get(k), b.get(k)
				if !bytes.Equal(x, y) || (x != nil) != (y != nil) {
					t.Fatal("lookup differs")
				}
			} else {
				d := make([]byte, 1+rng.Intn(240))
				d[0] = byte(i)
				a.put(k, d)
				b.put(k, d)
			}
			x, y := a.shard(k), b.shard(k)
			if x.bytes != y.bytes || y.bytes > limit || !slices.Equal(ord(&x.lru), ord(&y.lru)) {
				t.Fatal("LRU state differs")
			}
			if front := y.front.Load(); y.lru.Len() == 0 {
				if front != nil {
					t.Fatal("empty front")
				}
			} else if front != nil && front != y.lru.Front().Value.(*nsCacheEntry) {
				t.Fatal("wrong front")
			}
		}
	}
}
func TestMA732Concurrent(t *testing.T) {
	ks := keys(144, true)
	b := &ma732Cache{limit: 16 * 4096}
	data := make([][]byte, len(ks))
	for i := range data {
		data[i] = make([]byte, 4096)
		binary.LittleEndian.PutUint32(data[i], uint32(i))
	}
	var wg sync.WaitGroup
	for j := range 5 {
		wg.Go(func() {
			for x := range 20000 {
				i := (x*13 + j*111) % len(ks)
				if j < 2 || x%11 == 0 {
					b.put(ks[i], data[i])
				}
				if s := b.get(ks[i]); s != nil && (len(s) != 4096 || binary.LittleEndian.Uint32(s) != uint32(i)) {
					t.Errorf("wrong key on writer %d", j)
					return
				}
			}
		})
	}
	wg.Wait()
	for j := range b.shards {
		sh := &b.shards[j]
		if sh.bytes > b.limit {
			t.Fatal("over limit")
		}
		if f := sh.front.Load(); f != nil && sh.lru.Len() != 0 && f != sh.lru.Front().Value.(*nsCacheEntry) {
			t.Fatal("bad concurrent final front")
		}
	}
}
func cpuUS() int64 {
	var r syscall.Rusage
	if err := syscall.Getrusage(syscall.RUSAGE_SELF, &r); err != nil {
		panic(err)
	}
	return r.Utime.Nano()/1000 + r.Stime.Nano()/1000
}
func TestMA732Matrix(t *testing.T) {
	for _, distro := range []string{"hot", "zipf_shard", "rotate_shard", "scan_shard", "spread"} {
		same := distro != "spread"
		ks := keys(160, same)
		const unit = 16000
		payloads := make([][]byte, len(ks))
		for i := range payloads {
			payloads[i] = make([]byte, unit)
			payloads[i][0] = byte(i)
		}
		for _, workers := range []int{1, 2, 4} {
			reqs := make([][]int, workers)
			const total = 200000
			for j := range workers {
				reqs[j] = make([]int, total/workers)
				rng := rand.New(rand.NewSource(469 + int64(j)))
				z := rand.NewZipf(rng, 1.27, 1, 31)
				for i := range reqs[j] {
					switch distro {
					case "hot":
						reqs[j][i] = 0
					case "zipf_shard":
						reqs[j][i] = int(z.Uint64())
					case "rotate_shard":
						reqs[j][i] = (i + j) % 17
					case "scan_shard":
						reqs[j][i] = (i + j*17) % len(ks)
					case "spread":
						reqs[j][i] = rng.Intn(120)
					}
				}
			}
			for round := range 7 {
				for slot := range 3 {
					arm := (round + slot) % 3
					var c cache
					switch arm {
					case 0:
						c = &nsPageCache{limit: 32 * unit}
					case 1:
						c = &ma731Cache{limit: 32 * unit}
					case 2:
						c = &ma732Cache{limit: 32 * unit}
					}
					for i := range 32 {
						c.put(ks[i], payloads[i])
					}
					var wg sync.WaitGroup
					answers := make([][2]int, workers)
					runtime.GC()
					var m0, m1 runtime.MemStats
					runtime.ReadMemStats(&m0)
					gate := make(chan struct{})
					for j := range workers {
						wg.Go(func() {
							<-gate
							hits, sum := 0, 0
							for _, i := range reqs[j] {
								x := c.get(ks[i])
								if x != nil {
									if x[0] != byte(i) {
										panic("wrong cached bytes")
									}
									hits++
								} else {
									c.put(ks[i], payloads[i])
								}
								sum += i
							}
							answers[j] = [2]int{hits, sum}
						})
					}
					start, c0 := time.Now(), cpuUS()
					close(gate)
					wg.Wait()
					cpu, wall := cpuUS()-c0, time.Since(start)
					runtime.ReadMemStats(&m1)
					hits, sums := 0, 0
					for _, v := range answers {
						hits += v[0]
						sums += v[1]
					}
					t.Logf("MA732 shape=%s workers=%d round=%d slot=%d arm=%d cpu_us=%d wall_us=%d hits=%d sum=%d alloc_B=%d", distro, workers, round, slot, arm, cpu, wall.Microseconds(), hits, sums, m1.TotalAlloc-m0.TotalAlloc)
				}
			}
		}
	}
}
