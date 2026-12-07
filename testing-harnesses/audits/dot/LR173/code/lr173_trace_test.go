package main

import (
	"bytes"
	"fmt"
	"io"
	"maps"
	"slices"
	"testing"
)

func TestLR173NativeTrace(t *testing.T) {
	r := newDF22Remote(t)
	for _, size := range []int{1200000, 2400000} {
		dir, bodies := df22Store(t, 16, size)
		df22Init(t, dir, r, fmt.Sprintf("matrix/size%d", size))
		s, e := OpenStore(dir)
		if e != nil {
			t.Fatal(e)
		}
		opt := DefaultRemoteOffloadOptions()
		opt.Apply = true
		opt.BundleBelow = 2 << 20
		opt.BundleTarget = 5 << 20
		off, e := s.remoteOffload(opt)
		if e != nil || off.Packs == 0 {
			t.Fatal("offload", e, off)
		}
		rs, e := remoteStoreFor(dir)
		if e != nil {
			t.Fatal(e)
		}
		keys := slices.Sorted(maps.Keys(bodies))
		for _, n := range []int{4096, 16384, 65536, 0} {
			s.purgeReadCaches()
			for repeat := range 2 {
				var ob ma299Observation
				prior := rs.snapshot()
				ma299Observe.Store(&ob)
				requests := 8
				if n == 0 {
					requests = 2
				}
				for j := 0; j < requests; j++ {
					for i, k := range keys {
						full := bodies[k]
						entry, m, e := s.headServed("b", k)
						if e != nil || entry.size != int64(len(full)) {
							t.Fatal("head", k, e)
						}
						w := n
						if w == 0 {
							w = len(full)
						}
						start := 0
						if len(full) > w {
							start = (i*23337 + 7 + n*37 + j*172357) % (len(full) - w + 1)
						}
						rd := s.openServedReader(m, byteRange{int64(start), int64(start + w - 1)})
						response := make([]byte, 0, w)
						for {
							d, e := rd.next()
							if e == io.EOF {
								break
							}
							if e != nil {
								rd.close()
								t.Fatal("read", k, e)
							}
							response = append(response, d...)
						}
						rd.close()
						if !bytes.Equal(response, full[start:start+w]) {
							t.Fatal("range", k)
						}
					}
				}
				ma299Observe.Store(nil)
				remap := map[string]int{}
				ob.mu.Lock()
				for _, v := range ob.trace {
					i, ok := remap[v.key]
					if !ok {
						i = len(remap)
						remap[v.key] = i
					}
					fmt.Printf("TRACE173 %d %d %d %d %d %d %d %t\n", size, n, repeat, i, v.off, v.n, v.size, v.cached)
				}
				ob.mu.Unlock()
				stats := remoteStatsDelta(rs.snapshot(), prior)
				fmt.Printf("MA299 %d %d %d %d %d %d %d %d %d %d\n", size, n, repeat, len(keys)*requests, ob.single.Load(), ob.multi.Load(), ob.direct.Load(), ob.wireDemand.Load(), stats.Gets, stats.PageHits)
			}
		}
		if e = s.Close(); e != nil {
			t.Fatal(e)
		}
	}
}
