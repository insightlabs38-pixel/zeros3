package main

import (
	"math"
	"os"
	"path/filepath"
	"strings"
)

func (c *remoteDiskCache) evictToStock307(keep string, target int64) {
	for c.used > target {
		victim, oldest := "", int64(math.MaxInt64)
		for n, f := range c.files {
			if n != keep && f.inflight == 0 && f.last < oldest {
				victim, oldest = n, f.last
			}
		}
		if victim == "" {
			// Files from earlier processes are not open: evict those first.
			ents, _ := os.ReadDir(c.dir)
			for _, e := range ents {
				if n := e.Name(); n != keep && c.files[n] == nil && strings.HasSuffix(n, ".rpc") {
					path := filepath.Join(c.dir, n)
					charge := allocatedBytes(path)
					if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
						continue
					}
					c.used -= charge
					c.stats.DiskEvictions.Add(1)
					victim = n
					break
				}
			}
			if victim == "" {
				return
			}
			continue
		}
		f := c.files[victim]
		c.closeHandle(f)
		if err := os.Remove(filepath.Join(c.dir, victim)); err != nil && !os.IsNotExist(err) {
			return
		}
		c.used -= f.allocated
		delete(c.files, victim)
		c.stats.DiskEvictions.Add(1)
	}
}
