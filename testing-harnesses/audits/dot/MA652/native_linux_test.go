package main

import (
	"bytes"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestMA652TrackedEvictionCost(t *testing.T) {
	for _, n := range []int{128, 1024, 4096} {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			dir := t.TempDir()
			var stats remoteStats
			slot := remotePageBytes + 8
			limit := int64(n+1) * slot
			c := openRemoteDiskCache(dir, limit, &stats)
			if c == nil {
				t.Fatal("owned cache unavailable")
			}
			defer c.close()
			r := rand.New(rand.NewSource(652))
			page := make([]byte, remotePageBytes)
			if _, e := r.Read(page); e != nil {
				t.Fatal(e)
			}
			name := func(i int) string { return fmt.Sprintf("object-%06d.rpc", i) }
			for i := range n {
				c.put(name(i), 0, page)
			}
			if len(c.files) != n || stats.DiskWrites.Load() != int64(n) || stats.DiskEvictions.Load() != 0 {
				t.Fatal("prepressure fixture not exact")
			}
			const hot = 16
			for i := range hot {
				b, ok := c.get(name(i), 0, len(page))
				if !ok || !bytes.Equal(b, page) {
					t.Fatal("tracked seed short read")
				}
			}
			scans, visited := 0, 0
			trackVictims652 = func(n int) { scans++; visited += n }
			defer func() { trackVictims652 = nil }()
			start := time.Now()
			c.put(name(n), 0, page)
			elapsed := time.Since(start)
			trackVictims652 = nil
			target := limit * 9 / 10
			removed := int((limit - target + slot - 1) / slot)
			expected := removed*(n+1) - removed*(removed-1)/2
			expectedScans := removed
			if os.Getenv("MA652_BULK") == "1" && n >= 256 && removed > 8 {
				expectedScans = 9
				expected = 9*(n+1) - 36
			}
			if stats.DiskEvictions.Load() != int64(removed) || scans != expectedScans || visited != expected {
				t.Fatalf("nonmatching work: %d/%d scans, %d/%d visits, %d evictions", scans, expectedScans, visited, expected, stats.DiskEvictions.Load())
			}
			for i := 0; i <= n; i++ {
				_, err := os.Stat(filepath.Join(dir, name(i)))
				if i >= hot && i < hot+removed {
					if !os.IsNotExist(err) {
						t.Fatalf("old victim %d still exists", i)
					}
				} else {
					if err != nil {
						t.Fatalf("kept file %d: %v", i, err)
					}
				}
			}
			for _, i := range []int{0, hot - 1, hot + removed, n} {
				b, ok := c.get(name(i), 0, len(page))
				if !ok || !bytes.Equal(b, page) {
					t.Fatal("survivor differs")
				}
			}
			t.Logf("MA652 entries=%d removed=%d scans=%d visits=%d elapsedNS=%d exact=true", n, removed, scans, visited, elapsed.Nanoseconds())
		})
	}
}
