package main

import "testing"

// Postqualification attribution; the preregistered comparison is unchanged.
func TestLR11Geometry(t *testing.T) {
	old, adapt := remoteCacheBytes, remoteAdaptive
	remoteAdaptive = false
	defer func() { remoteCacheBytes, remoteAdaptive = old, adapt }()
	for _, name := range []string{"go-1", "kube-1", "python-1"} {
		f := lr11Setup(t, name)
		for _, lane := range []string{"mixed", "sequential"} {
			trace := lr11Trace(f, lane)
			for _, pages := range []int64{24, 32, 40, 48, 56, 64, 72, 80} {
				remoteCacheBytes = pages * remotePageBytes
				for rep := 0; rep < 2; rep++ {
					for _, mode := range [][]uint8{{0, 3}, {3, 0}}[rep] {
						lr11Case(t, f, lane, trace, mode, false, rep)
					}
				}
			}
		}
	}
}
