package main

import (
	"runtime"
	"testing"
	"unsafe"
)

var ma593Keep []*authCtx

func TestMA593RequestLayout(t *testing.T) {
	const n = 4096
	ma593Keep = make([]*authCtx, n)
	defer func() { ma593Keep = nil }()
	runtime.GC()
	var a, b runtime.MemStats
	runtime.ReadMemStats(&a)
	for i := range ma593Keep {
		ma593Keep[i] = new(authCtx)
	}
	runtime.ReadMemStats(&b)
	t.Logf("MA593 requestContextBytes=%d isolatedHeapBytesPerContext=%.2f allocations=%d", unsafe.Sizeof(authCtx{}), float64(b.TotalAlloc-a.TotalAlloc)/n, b.Mallocs-a.Mallocs)
}
