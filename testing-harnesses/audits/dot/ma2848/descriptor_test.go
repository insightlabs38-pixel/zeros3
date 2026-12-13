package main

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"os"
	"runtime"
	"testing"
)

type ma2848Key struct {
	tier tier
	id   string
}

func ma2848Stock(st *packState, k ma2848Key) bool {
	for i, p := range st.packs {
		if p.tier == k.tier && p.id == k.id && !st.isGone(uint32(i)) {
			return true
		}
	}
	return false
}
func ma2848Sig(k ma2848Key) uint64 {
	// Bounded prefix is only a prefilter. A matching signature always
	// verifies the full ID, tier and live bit.
	var s = uint64(k.tier) << 56
	for i := 0; i < min(len(k.id), 7); i++ {
		s |= uint64(k.id[i]) << uint(8*i)
	}
	return s
}
func ma2848BySig(st *packState, h []uint64, k ma2848Key) bool {
	want := ma2848Sig(k)
	for i, s := range h {
		if s != want {
			continue
		}
		p := &st.packs[i]
		if p.tier == k.tier && p.id == k.id && !st.isGone(uint32(i)) {
			return true
		}
	}
	return false
}
func ma2848Index(st *packState) map[ma2848Key]struct{} {
	out := make(map[ma2848Key]struct{}, len(st.packs))
	for i := range st.packs {
		if !st.isGone(uint32(i)) {
			p := &st.packs[i]
			out[ma2848Key{p.tier, p.id}] = struct{}{}
		}
	}
	return out
}
func ma2848Fixture(n int) *packState {
	st := &packState{packs: make([]packInfo, n), gone: make([]uint64, (n+63)/64)}
	for i := range st.packs {
		var k [8]byte
		binary.LittleEndian.PutUint64(k[:], uint64(i))
		st.packs[i] = packInfo{id: fmt.Sprintf("%x", sha256.Sum256(k[:])), tier: tier(i % 3)}
		if i%17 == 0 {
			st.gone[i>>6] |= 1 << (i & 63)
		}
	}
	// Same ID after a retired descriptor; also a differing tier.
	st.packs[n-1] = st.packs[0]
	st.packs[1] = st.packs[0]
	st.packs[1].tier = tierWarm
	return st
}
func TestMA2848DescriptorCosts(t *testing.T) {
	shape, arm := os.Getenv("MA2848_SHAPE"), os.Getenv("MA2848_MODE")
	var n, hits int
	switch shape {
	case "tiny":
		n, hits = 256, 50
	case "mid":
		n, hits = 4096, 50
	case "dense-miss":
		n, hits = 65536, 0
	case "dense-mixed":
		n, hits = 65536, 50
	case "dense-hit":
		n, hits = 65536, 100
	default:
		t.Skip("descriptor membership benchmark")
	}
	st := ma2848Fixture(n)
	const queries = 1024
	var q [queries]ma2848Key
	for i := range q {
		if i%100 < hits {
			p := &st.packs[(i*4321+11)%n]
			q[i] = ma2848Key{p.tier, p.id}
		} else {
			var missing [8]byte
			binary.LittleEndian.PutUint64(missing[:], 1<<33+uint64(i))
			q[i] = ma2848Key{tier(i % 3), fmt.Sprintf("%x", sha256.Sum256(missing[:]))}
		}
	}
	// All arms also check a matching retired descriptor, its surviving
	// duplicate, and the same digest in a different tier.
	q[0] = ma2848Key{st.packs[n-1].tier, st.packs[n-1].id}
	q[1] = ma2848Key{tierWarm, st.packs[0].id}
	q[2] = ma2848Key{tierCold, st.packs[0].id}
	q[3] = ma2848Key{st.packs[17].tier, st.packs[17].id}
	var a, b, c, d runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&a)
	t0 := df72CPU()
	var sig []uint64
	var table map[ma2848Key]struct{}
	if arm == "sig" {
		sig = make([]uint64, n)
		for i, p := range st.packs {
			sig[i] = ma2848Sig(ma2848Key{p.tier, p.id})
		}
	}
	if arm == "map" {
		table = ma2848Index(st)
	}
	build := df72CPU() - t0
	runtime.ReadMemStats(&b)
	use := func(k ma2848Key) bool {
		switch arm {
		case "stock":
			return ma2848Stock(st, k)
		case "sig":
			return ma2848BySig(st, sig, k)
		case "map":
			_, ok := table[k]
			return ok
		default:
			panic(arm)
		}
	}
	for _, k := range q {
		if use(k) != ma2848Stock(st, k) {
			t.Fatal("native descriptor membership differs", k)
		}
	}
	runtime.GC()
	runtime.ReadMemStats(&c)
	t0 = df72CPU()
	count := 0
	for _, k := range q {
		if use(k) {
			count++
		}
	}
	cpu := df72CPU() - t0
	runtime.ReadMemStats(&d)
	t.Logf("MA2848 shape=%s arm=%s pair=%s rows=%d hits=%d probes=%d build=%d memory=%d cpu=%d alloc=%d",
		shape, arm, os.Getenv("MA2848_PAIR"), n, count, len(q), build.Nanoseconds(), b.TotalAlloc-a.TotalAlloc, cpu.Nanoseconds(), d.TotalAlloc-c.TotalAlloc)
}
