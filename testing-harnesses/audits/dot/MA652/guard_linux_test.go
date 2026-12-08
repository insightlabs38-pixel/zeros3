package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestMA652OneVictimAndMixedFallback(t *testing.T) {
	for _, shape := range []string{"one", "mixed"} {
		t.Run(shape, func(t *testing.T) {
			const n = 1024
			dir := t.TempDir()
			var s remoteStats
			c := openRemoteDiskCache(dir, 1<<30, &s)
			if c == nil {
				t.Fatal("native cache unavailable")
			}
			p := make([]byte, remotePageBytes)
			copy(p, []byte("checked page for independent cache"))
			name := func(i int) string { return fmt.Sprintf("owned-%06d.rpc", i) }
			for i := range n {
				c.put(name(i), 0, p)
			}
			if len(c.files) != n {
				t.Fatal("incomplete owned seed")
			}
			if shape == "one" {
				defer c.close()
				var windows []int64
				for j := range 12 {
					start := time.Now()
					c.mu.Lock()
					c.evictTo("", c.used-c.slot())
					c.mu.Unlock()
					windows = append(windows, time.Since(start).Nanoseconds())
					if _, err := os.Stat(filepath.Join(dir, name(j))); !os.IsNotExist(err) {
						t.Fatalf("wrong victim %d: %v", j, err)
					}
				}
				if s.DiskEvictions.Load() != 12 {
					t.Fatal("wrong one-victim count")
				}
				t.Logf("MA652 one ns=%v exact=true", windows)
				return
			}
			c.close()
			var m remoteStats
			c = openRemoteDiskCache(dir, 1<<30, &m)
			if c == nil {
				t.Fatal("cache reopen failed")
			}
			defer c.close()
			const tracked = 340
			keep := name(1)
			got, ok := c.get(keep, 0, len(p))
			if !ok || !bytes.Equal(got, p) {
				t.Fatal("kept payload unavailable")
			}
			for i := 2; i < tracked+2; i++ {
				if _, ok := c.get(name(i), 0, len(p)); !ok {
					t.Fatal("tracked shaping hit missing")
				}
			}
			want := c.used / int64(n)
			if want <= 0 || want*n != c.used {
				t.Fatal("fixture inconsistent block charge")
			}
			c.mu.Lock()
			c.evictTo(keep, c.used-int64(tracked+1)*want)
			c.mu.Unlock()
			if m.DiskEvictions.Load() != tracked+1 || c.used != int64(n-tracked-1)*want {
				t.Fatal("wrong count/charge transitioning to inherited files")
			}
			for i := range n {
				_, err := os.Stat(filepath.Join(dir, name(i)))
				deleted := i == 0 || i >= 2 && i < tracked+2
				if deleted != os.IsNotExist(err) || (!deleted && err != nil) {
					t.Fatalf("mixed victim set differs at %d: %v", i, err)
				}
			}
			got, ok = c.get(keep, 0, len(p))
			if !ok || !bytes.Equal(got, p) {
				t.Fatal("kept file changed")
			}
			t.Logf("MA652 mixed removed=%d blocks=%d exact=true", m.DiskEvictions.Load(), c.used)
		})
	}
}
