package main

import (
	"crypto/sha256"
	"encoding/binary"
	"os"
	"reflect"
	"runtime"
	"testing"
)

func ma2821Fixture(shape string, n int) (*coldCarry, []compactCandidate) {
	cc := &coldCarry{recs: make(map[[32]byte]coldCarryRec, n)}
	g := make([]compactCandidate, n)
	for i := range g {
		var x [8]byte
		binary.LittleEndian.PutUint64(x[:], uint64(i))
		size := int64(93 + ((i * 67) % 500))
		g[i] = compactCandidate{sum: sha256.Sum256(x[:]), size: size, rank: uint32(i + 1)}
		if i%7 == 0 {
			continue
		}
		family := 0
		switch shape {
		case "dense":
			family = i % 4
		case "fragmented":
			family = i / 13
		case "sparse":
			if i%8 == 0 {
				family = 2 + i/8
			}
		default:
			panic(shape)
		}
		// Family zero is a real present cold record without a dictionary, unlike absent rows.
		var d [32]byte
		binary.LittleEndian.PutUint64(d[:], uint64(family))
		cc.recs[g[i].sum] = coldCarryRec{dict: d, e: packEntry{stored: uint32(size / 3)}}
	}
	return cc, g
}

func TestMA2821FamilyOrder(t *testing.T) {
	for _, shape := range []string{"dense", "fragmented", "sparse"} {
		for _, n := range []int{0, 1, 13, 64, 301} {
			cc, g := ma2821Fixture(shape, n)
			for _, m := range []int64{0, 13, 1024, 8192, 1 << 20} {
				for _, stored := range []int64{0, 1 << 8, 1 << 20} {
					a := cc.ma2821FamilyCopies(g, m, stored)
					b := cc.families(g, m, stored)
					if !reflect.DeepEqual(a, b) {
						t.Fatalf("shape=%s n=%d min=%d stored=%d", shape, n, m, stored)
					}
				}
			}
		}
	}
}

func TestMA2821FamilyCosts(t *testing.T) {
	shape := os.Getenv("MA2821_SHAPE")
	if shape == "" {
		t.Skip("family planner benchmark only")
	}
	cc, g := ma2821Fixture(shape, 65536)
	const minSize int64 = 1 << 20
	const minStored int64 = 1 << 17
	const reps = 12
	c := cc.ma2821FamilyCopies(g, minSize, minStored)
	plan := cc.families(g, minSize, minStored)
	if !reflect.DeepEqual(c, plan) {
		t.Fatal("packing family order differs")
	}
	runtime.GC()
	var a, z runtime.MemStats
	runtime.ReadMemStats(&a)
	start := df72CPU()
	for i := 0; i < reps; i++ {
		plan = cc.families(g, minSize, minStored)
	}
	cpu := df72CPU() - start
	runtime.ReadMemStats(&z)
	t.Logf("MA2821 shape=%s arm=%s pair=%s groups=%d rows=%d reps=%d alloc=%d cpu=%d",
		shape, os.Getenv("MA2821_MODE"), os.Getenv("MA2821_PAIR"), len(plan), len(g), reps, z.TotalAlloc-a.TotalAlloc, cpu.Nanoseconds())
}
