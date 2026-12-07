package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"fmt"
	"math/rand"
	"os"
	"slices"
	"testing"
)

func TestLR229NaturalReleaseSourceFanout(t *testing.T) {
	root := os.Getenv("LR222_INPUT")
	if root == "" {
		t.Fatal("set LR222_INPUT")
	}
	for _, row := range []struct{ name, a, b, ha, hb string }{
		{"lua", "lua-5.4.8.tar.gz", "lua-5.4.9.tar.gz", "4f18ddae154e793e46eeab727c59ef1c0c0c2b744e7b94219710d76f530629ae", "2335b6c582a52654f94612bf10d2f4672805d05329aa6568b1d8cd9e5c6fb8e6"},
		{"nginx", "nginx-1.28.2.tar.gz", "nginx-1.28.3.tar.gz", "20e5e0f2c917acfb51120eec2fba9a4ba4e1e10fd28465067cc87a7d81a829a3", "2c96a946bfb0882a21744ed429770a2123ae1828c7c48665092993ddee91a918"},
	} {
		a := lr222Read(t, root, row.a, row.ha)
		b := lr222Read(t, root, row.b, row.hb)
		for _, direction := range []string{"older-basis", "newer-basis"} {
			base, target := a, b
			if direction == "newer-basis" {
				base, target = b, a
			}
			t.Run(row.name+"/"+direction, func(t *testing.T) {
				for _, mode := range []string{"relative", "distance-corrected", "direct"} {
					store := map[[32]byte][]byte{}
					emit := func(p []byte) [32]byte { h := sha256.Sum256(p); store[h] = p; return h }
					var sources []repMember
					for i := 0; i < len(base); {
						n := findCDCBoundary(base[i:], true)
						p := base[i : i+n]
						i += n
						sources = append(sources, repMember{Role: repStored, SHA: emit(p), Size: int64(n)})
					}
					p, _, stats, e := compileDeflateTranslation(context.Background(), base, target, mode, sources, emit)
					if e != nil {
						t.Fatal(mode, e)
					}
					parsed, e := parseDeflateTranslate(p)
					if e != nil {
						t.Fatal(e)
					}
					var current map[int]int
					fetch := func(i int, h [32]byte) ([]byte, error) {
						data, ok := store[h]
						if !ok {
							return nil, fmt.Errorf("component not listed")
						}
						if i < len(sources) {
							current[i] = len(data)
						}
						return data, nil
					}
					current = map[int]int{}
					got, fullWork, e := parsed.readMembersContext(nil, 0, len(target), len(p), fetch)
					if e != nil || !bytes.Equal(got, target) {
						t.Fatal("whole exact", e)
					}
					touched := 0
					for _, n := range current {
						touched += n
					}
					unique := len(current)
					var smallBytes []int
					var smallN []int
					rr := rand.New(rand.NewSource(229))
					for i := range 120 {
						at := rr.Intn(len(target) - 4096)
						current = map[int]int{}
						got, _, e := parsed.readMembersContext(nil, at, 4096, len(p), fetch)
						if e != nil || !bytes.Equal(got, target[at:at+4096]) {
							t.Fatal(mode, i, e)
						}
						used := 0
						for _, n := range current {
							used += n
						}
						smallBytes = append(smallBytes, used)
						smallN = append(smallN, len(current))
					}
					slices.Sort(smallBytes)
					slices.Sort(smallN)
					df0Log(t, "LR229", map[string]any{"family": row.name, "direction": direction, "mode": mode, "basis_bytes": len(base), "basis_chunks": len(sources),
						"planned_blocks": stats.PlannedBlocks, "all_chunks_touched": unique, "basis_bytes_touched": touched, "whole_work_B": fullWork,
						"range_p50_basis_B": smallBytes[len(smallBytes)/2], "range_p95_basis_B": smallBytes[95*len(smallBytes)/100], "range_p95_basis_chunks": smallN[95*len(smallN)/100]})
				}
			})
		}
	}
}
