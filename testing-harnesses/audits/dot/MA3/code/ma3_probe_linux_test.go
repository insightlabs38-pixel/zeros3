package main

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"math/rand/v2"
	"testing"
)

func ma3Digest(x uint64) [32]byte {
	var buf [8]byte
	binary.LittleEndian.PutUint64(buf[:], x)
	return sha256.Sum256(buf[:])
}

const ma3File = "r0000000000000001.zlr"

func ma3Run(b *testing.B, n int, cache *locRowCache) (*locRun, string) {
	b.Helper()
	dir := b.TempDir()
	var stats locRunStats
	recs := make([]locRec, n)
	for i := range recs {
		recs[i] = locRec{sum: ma3Digest(uint64(i)), lc: 8, stored: 8, offLo: uint32(packHeaderSize + packRecordHeaderSize + 52*i)}
	}
	ix := buildLocIndex(recs, func(_, _ *locRec) { b.Fatal("clash") })
	w, err := newLocRunWriter(dir, n)
	if err != nil {
		b.Fatal(err)
	}
	defer w.abort()
	for i := range ix.recs {
		if err := w.add(&ix.recs[i]); err != nil {
			b.Fatal(err)
		}
	}
	w.packs = []locRunPack{{info: packInfo{id: fmt.Sprintf("%064x", 1), size: int64(n)*(52+52) + 80, records: n}, rows: n}}
	r, err := w.finish(dir, ma3File, &stats, cache)
	if err != nil {
		b.Fatal(err)
	}
	b.Cleanup(func() { r.f.Close() })
	return r, dir
}

func BenchmarkMA3Run(b *testing.B) {
	for _, n := range []int{128, 65536, 1048576} {
		b.Run(fmt.Sprintf("n%d", n), func(b *testing.B) {
			r, dir := ma3Run(b, n, newLocRowCache(4<<20))
			b.Run("open", func(b *testing.B) {
				var st locRunStats
				b.ReportAllocs()
				for b.Loop() {
					x, err := openLocRun(dir, ma3File, &st, nil)
					if err != nil || x.count != n {
						b.Fatalf("bad open: %v", err)
					}
					if err := x.f.Close(); err != nil {
						b.Fatal(err)
					}
				}
			})
			lv := &locRunLevel{run: r, bind: []uint32{0}, paths: []string{""}}
			st := &packState{levels: []*locIndex{{run: lv}}}
			rng := rand.New(rand.NewPCG(21, 31))
			keys := [3][][32]byte{}
			for i := 0; i < 8192; i++ {
				h := ma3Digest(uint64(rng.IntN(min(n, 512))))
				m := ma3Digest(uint64(n + i))
				keys[0] = append(keys[0], m)
				keys[1] = append(keys[1], h)
				keys[2] = append(keys[2], [][32]byte{h, m, m, m}[i%4])
			}
			for k, label := range []string{"miss", "hit", "mixed"} {
				b.Run(label, func(b *testing.B) {
					for i, q := range keys[k] {
						got := st.best(&q)
						want := k == 1 || (k == 2 && i%4 == 0)
						if (got != nil) != want || got != nil && got.sum != q {
							b.Fatal("lookup mismatch")
						}
					}
					b.ReportAllocs()
					i := 0
					for b.Loop() {
						ma3Found = st.best(&keys[k][i])
						i = (i + 1) & 8191
					}
				})
			}
		})
	}
}

var ma3Found *locRec
