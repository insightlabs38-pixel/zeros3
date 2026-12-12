//go:build linux

package main

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func ma2335Reset() {
	c := &remoteReadIndexes
	c.Lock()
	c.m, c.order, c.used = map[remoteReadIndexKey]*remoteReadIndex{}, nil, 0
	c.Unlock()
}

func TestMA2335SidecarChargePressure(t *testing.T) {
	oldBudget := remoteReadIndexCacheBytes
	defer func() { remoteReadIndexCacheBytes = oldBudget; ma2335Charge.Store(false); ma2335Reset() }()
	backend := newDF22Remote(t)
	dir, _ := df22Store(t, 6, 1_200_000)
	s := df23Offload(t, dir, backend, "")
	defer s.Close()
	var stub string
	var body *remoteBody
	for _, p := range s.packSnap().packs {
		if b := remoteBodyAt(p.path); b != nil && b.side.ReadIndexBytes > 0 {
			body, stub = b, p.path
			break
		}
	}
	if body == nil {
		t.Fatal("no real stub")
	}
	first := body.readIndex(stub)
	if first == nil || len(first.offsets) == 0 {
		t.Fatal("stub had no verified entries")
	}
	raw := int64(len(first.raw))
	count := len(first.offsets)
	charged := raw + int64(16*count+8)
	const copies = 64
	names := make([]string, copies)
	tmp := t.TempDir()
	for i := range names {
		names[i] = filepath.Join(tmp, fmt.Sprintf("charge-%d", i))
		mustOK(t, os.Link(stub, names[i]))
	}
	for rep := range 3 {
		for arm := range 3 {
			mode := (rep + arm) % 3
			for _, band := range []string{"raw-enough", "actual-enough"} {
				budget := raw * copies
				if band == "actual-enough" {
					budget = charged * copies
				}
				remoteReadIndexCacheBytes = budget
				for _, kind := range []string{"hot4", "reverse", "rotate", "sparse"} {
					ma2335Reset()
					ma2335Charge.Store(mode == 1)
					previous := make([]*remoteReadIndex, copies)
					for wave := range 4 {
						loads := 0
						const n = 512
						for i := range n {
							k := i % copies
							if kind == "reverse" && wave%2 == 1 {
								k = copies - 1 - k
							}
							if kind == "hot4" {
								k = i % 4
							}
							if kind == "sparse" && i%4 != 0 {
								k = i % 8
							}
							ri := body.readIndex(names[k])
							if ri == nil || len(ri.offsets) != count || ri.offsets[0] != first.offsets[0] {
								t.Fatal("bad cached or reparsed index", mode, kind, wave)
							}
							if ri != previous[k] {
								loads++
								previous[k] = ri
							}
						}
						c := &remoteReadIndexes
						c.Lock()
						resident, used := len(c.m), c.used
						if used > budget || resident > copies || mode == 1 && used != int64(resident)*charged || mode != 1 && used != int64(resident)*raw {
							t.Fatal("inconsistent charge", mode, used, budget, resident)
						}
						c.Unlock()
						actual := int64(resident) * charged
						t.Logf("MA2335 row rep=%d mode=%d band=%s kind=%s wave=%d requests=%d loads=%d resident=%d used=%d actual=%d budget=%d raw=%d entrycharge=%d", rep, mode, band, kind, wave, n, loads, resident, used, actual, budget, raw, charged)
					}
				}
			}
		}
	}
}
