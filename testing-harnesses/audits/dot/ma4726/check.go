package main

import (
	"bytes"
	"fmt"
	"math/rand/v2"
	"testing"
)

func TestMA4726LocalReadSpanCoverage(t *testing.T) {
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	draw := func(seed uint64, n int) []byte {
		r := rand.New(rand.NewPCG(seed, 6))
		p := make([]byte, n)
		for i := range p {
			p[i] = byte(r.IntN(256))
		}
		return p
	}
	phase := []struct {
		name string
		body []byte
	}{
		{"medium-random", draw(60, 3<<20)}, {"large-random", draw(61, 24<<20)},
		{"text", bytes.Repeat([]byte("metadata sequence and corpus entry\n"), 65536)},
		{"repeated", bytes.Repeat(draw(62, 1<<20), 12)},
		{"small", draw(63, 4096)},
	}
	for _, p := range phase {
		if _, e = s.PutObject("b", p.name, p.body, "application/octet-stream", nil); e != nil {
			t.Fatal(e)
		}
	}
	s.sealSegments()
	st := s.packSnap()
	for _, p := range phase {
		_, sm, e := s.headServed("b", p.name)
		if e != nil {
			t.Fatal(e)
		}
		_, got, e := s.GetObject("b", p.name)
		if e != nil || !bytes.Equal(p.body, got) {
			t.Fatal("readback differs", p.name)
		}
		for _, capBytes := range []int64{256 << 10, 512 << 10, 1 << 20} {
			records, reads, nonlocal := sm.chunkCount(), 0, 0
			for i := 0; i < records; i++ {
				loc, ok := st.lookup(sm.sum(i))
				if !ok || loc.tier != tierHot || st.packs[loc.pack].open || loc.codec != packCodecRaw || remoteBodyAt(st.packs[loc.pack].path) != nil {
					nonlocal++
				}
			}
			var wanted, touched int64
			priorPack := int32(-1)
			var priorEnd, groupStart int64
			for i := 0; i < records; i++ {
				sum := sm.sum(i)
				loc, ok := st.lookup(sum)
				if !ok || loc.tier != tierHot || st.packs[loc.pack].open || loc.codec != packCodecRaw || remoteBodyAt(st.packs[loc.pack].path) != nil {
					reads++
					priorPack = -1
					continue
				}
				rh := st.locEntry(sum, loc).recHdr()
				start, end := int64(loc.off)-rh, int64(loc.off)+int64(loc.stored)
				wanted += end - start
				if loc.pack != priorPack || start != priorEnd || end-groupStart > capBytes {
					reads++
					groupStart = start
				}
				touched += end - start
				priorPack, priorEnd = loc.pack, end
			}
			if reads > records || touched != wanted {
				t.Fatal("impossible span accounting")
			}
			fmt.Printf("MA4726 body=%s cap=%d chunks=%d fallback=%d ideal_reads=%d physical_bytes=%d\n", p.name, capBytes, records, nonlocal, reads, touched)
		}
	}
}
