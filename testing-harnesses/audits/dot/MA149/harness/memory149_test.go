package main

import (
	"fmt"
	"runtime"
	"testing"
)

func TestMA149ResidentCost(t *testing.T) {
	for _, n := range []int{512, 8192, 32768} {
		ks := keys149(n)
		ri := &remoteReadIndex{bytes: 640}
		for i := 0; i < 8; i++ {
			for j := 0; j < 2; j++ {
				linked := (i+j)%2 != 0
				runtime.GC()
				var a, b runtime.MemStats
				runtime.ReadMemStats(&a)
				if linked {
					c := &linked149{by: make(map[remoteReadIndexKey]*node149), budget: 32 << 20}
					for _, k := range ks {
						c.add(k, ri)
					}
					runtime.GC()
					runtime.ReadMemStats(&b)
					runtime.KeepAlive(c)
				} else {
					c := &array149{by: make(map[remoteReadIndexKey]*remoteReadIndex), budget: 32 << 20}
					for _, k := range ks {
						c.add(k, ri)
					}
					runtime.GC()
					runtime.ReadMemStats(&b)
					runtime.KeepAlive(c)
				}
				fmt.Printf("MEM149\t%d\t%d\t%t\t%d\n", n, i, linked, int64(b.HeapAlloc)-int64(a.HeapAlloc))
			}
			runtime.KeepAlive(ks)
			runtime.KeepAlive(ri)
		}
	}
}
