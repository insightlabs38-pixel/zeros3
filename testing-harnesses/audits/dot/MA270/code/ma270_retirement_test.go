package main

import (
	"fmt"
	"io"
	"testing"
)

func retire270(c *verifiedBodyCache, epoch uint64) (retired int) {
	for k, b := range c.cache {
		if k.cacheEpoch >= epoch || b.refs != 0 {
			continue
		}
		delete(c.cache, k)
		c.size -= cap(b.data)
		c.stats.Evicted++
		retired++
	}
	c.stats.Resident = c.size
	return
}
func TestMA270ReplayEpochRetirement(t *testing.T) {
	const asize = 32 << 10
	for mode := range 2 {
		for pinnedN := range 5 {
			c := newVerifiedBodyCache(8 * asize)
			rs := []*verifiedBodyReader{}
			var key [8]verifiedReplayRevision
			for i := range key {
				key[i] = verifiedReplayRevision{bucket: "b", key: fmt.Sprint(i), cacheEpoch: 11}
				c.putLocked(key[i], make([]byte, asize), int64(i+1), nil)
			}
			for k := 0; k < pinnedN; k++ {
				body := c.cache[key[k]]
				body.data[3] = byte(k + 1)
				body.refs++
				rs = append(rs, &verifiedBodyReader{body: body, cache: c, pos: 3, end: 4})
			}
			if mode == 1 {
				retire270(c, 12)
			}
			keptBefore := c.size
			live := [2]verifiedReplayRevision{{bucket: "b", key: "new1", cacheEpoch: 12}, {bucket: "b", key: "new2", cacheEpoch: 12}}
			for _, x := range live {
				c.putLocked(x, make([]byte, asize), 50, nil)
			}
			for k, r := range rs {
				b, e := r.next()
				if e != nil || len(b) != 1 || b[0] != byte(k+1) {
					t.Fatal(mode, k, b, e)
				}
				_, e = r.next()
				if e != io.EOF {
					t.Fatal(e)
				}
				r.close()
			}
			if mode == 1 {
				retire270(c, 12)
			}
			charge := 0
			old := 0
			for k, b := range c.cache {
				charge += cap(b.data)
				if k.cacheEpoch != 12 {
					old++
				}
			}
			if charge != c.size || c.stats.Resident != c.size || c.size > c.limit {
				t.Fatal(mode, pinnedN, charge, c.size, c.stats)
			}
			if mode == 1 && (old != 0 || keptBefore != pinnedN*asize) {
				t.Fatal(mode, pinnedN, old, keptBefore)
			}
			fmt.Printf("MA270 mode=%d pinned=%d afterpurge=%d final=%d stale=%d\n", mode, pinnedN, keptBefore, c.size, old)
		}
	}
}
