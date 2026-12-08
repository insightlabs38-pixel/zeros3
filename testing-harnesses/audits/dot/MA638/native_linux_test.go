package main

import (
	"bytes"
	"fmt"
	"testing"
	"time"
)

func TestMA638RemoteDiskPressure(t *testing.T) {
	for _, n := range []int{48, 768} {
		for _, pressure := range []bool{false, true} {
			t.Run(fmt.Sprintf("files-%d/pressure-%t", n, pressure), func(t *testing.T) {
				var stats remoteStats
				d := t.TempDir()
				c := openRemoteDiskCache(d, 512<<20, &stats)
				if c == nil {
					t.Fatal("owned cache not open")
				}
				defer c.close()
				name := func(i int) string { return fmt.Sprintf("obj-%08d.rpc", i) }
				page := func(i int) []byte { return genRandomBytes(int64(i)+638, int(remotePageBytes)) }
				for i := range n {
					c.put(name(i), 0, page(i))
				}
				physical := c.bytes()
				if physical < 14*1024*int64(n) || len(c.files) != n {
					t.Fatalf("incomplete physical seed: %d B, %d files", physical, len(c.files))
				}
				if pressure {
					c.limit = physical + 4*c.block
				}
				var scans, files, dirty int
				var proof time.Duration
				profileReconcile638 = func(elapsed time.Duration, total, unsettled int) {
					scans++
					files += total
					dirty += unsettled
					proof += elapsed
				}
				defer func() { profileReconcile638 = nil }()
				var elapsed time.Duration
				baselineW := stats.DiskWrites.Load()
				for i := n; i < n+384; i++ {
					want := page(i)
					a := time.Now()
					c.put(name(i), 0, want)
					elapsed += time.Since(a)
					got, ok := c.get(name(i), 0, len(want))
					if !ok || !bytes.Equal(got, want) {
						t.Fatalf("put/get receipt differs on %d", i)
					}
				}
				profileReconcile638 = nil
				physical = c.bytes()
				if stats.DiskWrites.Load()-baselineW != 384 || physical > c.limit || c.pending != 0 {
					t.Fatalf("reservation invariants: writes=%d physical=%d limit=%d pending=%d", stats.DiskWrites.Load()-baselineW, physical, c.limit, c.pending)
				}
				t.Logf("MA638 profile files=%d pressure=%v writes=384 evicted=%d scans=%d trackedVisits=%d unsettledVisits=%d putNS=%d scanNS=%d finalBytes=%d exact=true", n, pressure, stats.DiskEvictions.Load(), scans, files, dirty, elapsed.Nanoseconds(), proof.Nanoseconds(), physical)
			})
		}
	}
}
