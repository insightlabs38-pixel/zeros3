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

func TestLR230NaturalReleaseBasisGranularity(t *testing.T) {
	root := os.Getenv("LR222_INPUT")
	if root == "" {
		t.Fatal("set LR222_INPUT")
	}
	for _, row := range []struct{ name, a, b, ha, hb string }{
		{"lua", "lua-5.4.8.tar.gz", "lua-5.4.9.tar.gz", "4f18ddae154e793e46eeab727c59ef1c0c0c2b744e7b94219710d76f530629ae", "2335b6c582a52654f94612bf10d2f4672805d05329aa6568b1d8cd9e5c6fb8e6"},
		{"nginx", "nginx-1.28.2.tar.gz", "nginx-1.28.3.tar.gz", "20e5e0f2c917acfb51120eec2fba9a4ba4e1e10fd28465067cc87a7d81a829a3", "2c96a946bfb0882a21744ed429770a2123ae1828c7c48665092993ddee91a918"},
	} {
		base := lr222Read(t, root, row.a, row.ha)
		target := lr222Read(t, root, row.b, row.hb)
		t.Run(row.name, func(t *testing.T) {
			for _, fixed := range []int{0, 32 << 10, 8 << 10} {
				objects := map[[32]byte][]byte{}
				emit := func(p []byte) [32]byte { h := sha256.Sum256(p); objects[h] = bytes.Clone(p); return h }
				get := func(h [32]byte) ([]byte, error) {
					if b, ok := objects[h]; ok {
						return b, nil
					}
					return nil, fmt.Errorf("unlisted component")
				}
				parts := func(f int) []repMember {
					var members []repMember
					for i := 0; i < len(base); {
						n := min(f, len(base)-i)
						if f == 0 {
							n = findCDCBoundary(base[i:], true)
						}
						p := base[i : i+n]
						i += n
						members = append(members, repMember{Role: repStored, SHA: emit(p), Size: int64(n)})
					}
					return members
				}
				source := parts(fixed)
				p, mem, stats, e := compileDeflateTranslation(context.Background(), base, target, "relative", source, emit)
				if e != nil {
					t.Fatal(e)
				}
				obj := &repObject{Kind: repKindDeflateTranslate, Size: int64(len(target)), Members: mem, Recipe: p}
				wire, e := obj.marshal()
				if e != nil {
					t.Fatal(e)
				}
				// The first pack can share a differently partitioned basis if the producer
				// can replace its physical layout. The second keeps the old CDC residency.
				a := lr220Store(t, mem, get, wire, true)
				z := lr220Store(t, append(slices.Clone(mem), parts(0)...), get, wire, true)
				bin, e := parseDeflateTranslate(p)
				if e != nil {
					t.Fatal(e)
				}
				var fetched []int
				rr := rand.New(rand.NewSource(230))
				for _, pack := range []lr220Packed{a, z} {
					b, e := pack.get(pack.id)
					if e != nil || !bytes.Equal(b, wire) {
						t.Fatal("root", e)
					}
					seen := map[int]int{}
					look := func(i int, id [32]byte) ([]byte, error) {
						b, e := pack.get(id)
						if e == nil && i < len(source) {
							seen[i] = len(b)
						}
						return b, e
					}
					data, _, e := bin.readMembersContext(nil, 0, len(target), len(p), look)
					if e != nil || !bytes.Equal(data, target) {
						t.Fatal("whole", e)
					}
					if pack.id != a.id {
						t.Fatal("different semantic root")
					}
				}
				for i := range 80 {
					at := rr.Intn(len(target) - 4096)
					count := 0
					b, _, e := bin.readMembersContext(nil, at, 4096, len(p), func(i int, h [32]byte) ([]byte, error) {
						b, e := a.get(h)
						if e == nil && i < len(source) {
							count += len(b)
						}
						return b, e
					})
					if e != nil || !bytes.Equal(b, target[at:at+4096]) {
						t.Fatal("range", i, e)
					}
					fetched = append(fetched, count)
				}
				slices.Sort(fetched)
				df0Log(t, "LR230", map[string]any{"family": row.name, "fixed_B": fixed, "source_count": len(source), "target_B": len(target),
					"planned_blocks": stats.PlannedBlocks, "shared_layout_alloc": a.alloc, "existing_cdc_plus_candidate_alloc": z.alloc,
					"p50_source_B": fetched[len(fetched)/2], "p95_source_B": fetched[95*len(fetched)/100]})
			}
		})
	}
}
