package main

import (
	"fmt"
	"os"
	"syscall"
	"testing"
)

func TestMA665RejectedFillsDoNotCreateEmptyEntries(t *testing.T) {
	for _, scenario := range []string{"too-small", "below-floor"} {
		t.Run(scenario, func(t *testing.T) {
			limit := int64(8 << 20)
			if scenario == "too-small" {
				limit = 16 << 10
			}
			c, s := cache664(t, limit)
			if scenario == "below-floor" {
				existing := genRandomBytes(666, int(remotePageBytes))
				c.put("incumbent.rpc", 0, existing)
				if _, ok := c.get("incumbent.rpc", 0, len(existing)); !ok {
					t.Fatal("incumbent fixture missing")
				}
				cacheSpare664 = func(string, int64) bool { return false }
			}
			data := genRandomBytes(665, int(remotePageBytes))
			for i := range 4096 {
				c.put(fmt.Sprintf("%032x.rpc", i), 5, data)
			}
			entries, e := os.ReadDir(c.dir)
			if e != nil {
				t.Fatal(e)
			}
			var st syscall.Stat_t
			if e := syscall.Stat(c.dir, &st); e != nil {
				t.Fatal(e)
			}
			t.Logf("MA665 scenario=%s entries=%d dir_allocated=%d charge=%d skipped=%d open=%d", scenario, len(entries), st.Blocks*512, c.bytes(), s.DiskSkips.Load(), c.open)
			if s.DiskSkips.Load() != 4096 || c.pending660 != 0 || c.bytes() != 0 {
				t.Fatal("bad missed admission accounting")
			}
			if os.Getenv("MA665_REFERENCE") == "1" {
				if len(entries) != 4096 {
					t.Fatal("reference did not leave zero-byte entries")
				}
			} else if len(entries) != 0 || c.open != 0 {
				t.Fatal("denied admission created files")
			}
		})
	}
}
