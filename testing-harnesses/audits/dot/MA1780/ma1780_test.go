package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"runtime"
	"sort"
	"sync"
	"testing"
	"time"
)

func TestMA1780NativeDurablePublish(t *testing.T) {
	type item struct {
		p   []byte
		sum [32]byte
	}
	items := make([]item, 512)
	for i := range items {
		p := make([]byte, 8192)
		for j := 0; j < len(p); j += 32 {
			h := sha256.Sum256([]byte(fmt.Sprintf("MA1780:%d/%d", i, j)))
			copy(p[j:], h[:])
		}
		items[i] = item{p, sha256.Sum256(p)}
	}
	for _, warm := range []bool{false, true} {
		for _, clients := range []int{1, 4} {
			var check [4][]string
			for pair := range 4 {
				for j := range 3 {
					arm := (j + pair) % 3
					ma1780Arm = arm
					root := t.TempDir()
					s, e := OpenStore(root)
					if e != nil {
						t.Fatal(e)
					}
					if warm {
						f := make([]casStaged, len(items))
						for i, it := range items {
							f[i].sum = it.sum
						}
						if _, e = s.casEnsureShardDirs(f); e != nil {
							t.Fatal(e)
						}
					}
					var a, b runtime.MemStats
					runtime.GC()
					runtime.ReadMemStats(&a)
					start := time.Now()
					var wg sync.WaitGroup
					errc := make(chan error, clients)
					for c := range clients {
						wg.Go(func() {
							for pos := c * 128; pos < len(items); pos += clients * 128 {
								f := make([]casStaged, 0, 128)
								for _, it := range items[pos : pos+128] {
									tmp, e := s.casStage(it.p)
									if e != nil {
										errc <- e
										return
									}
									f = append(f, casStaged{sum: it.sum, tmp: tmp})
								}
								if e := s.casFlushFiles(f); e != nil {
									errc <- e
									return
								}
							}
						})
					}
					wg.Wait()
					close(errc)
					ns := time.Since(start).Nanoseconds()
					runtime.ReadMemStats(&b)
					for e := range errc {
						t.Fatal(e)
					}
					if e = s.Close(); e != nil {
						t.Fatal(e)
					}
					s, e = OpenStore(root)
					if e != nil {
						t.Fatal(e)
					}
					var paths []string
					for _, it := range items {
						p, e := s.casRead(it.sum)
						if e != nil || !bytes.Equal(p, it.p) {
							t.Fatal("durable content changed", e)
						}
						paths = append(paths, fmt.Sprintf("%02x%02x", it.sum[0], it.sum[1]))
					}
					sort.Strings(paths)
					if check[pair] == nil {
						check[pair] = paths
					} else if !equalPathList(paths, check[pair]) {
						t.Fatal("shards differed")
					}
					if e = s.Close(); e != nil {
						t.Fatal(e)
					}
					t.Logf("MA1780 row warm=%t clients=%d pair=%d arm=%d ns=%d allocated=%d mallocs=%d exact=%d", warm, clients, pair, arm, ns, b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs, len(items))
				}
			}
		}
	}
	ma1780Arm = 0
}
func equalPathList(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
