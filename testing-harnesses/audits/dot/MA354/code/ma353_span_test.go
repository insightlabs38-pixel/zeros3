package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"testing"
)

func ma353Fixture(t testing.TB, log uint8, n int) (*packState, packLoc, []byte, [32]byte) {
	t.Helper()
	s, e := openStoreWith(t.TempDir(), true, true, true)
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { s.Close() })
	raw := make([]byte, n)
	for i := range raw {
		raw[i] = byte((i/11 + i/4096) % 17)
	}
	comp := &packCompressor{blockLog: log}
	b, e := s.newPackBuilder(tierHot, nil, 1)
	if e != nil {
		t.Fatal(e)
	}
	data, ok := comp.encodeBlocked(raw)
	if !ok {
		t.Fatal("record did not compress")
	}
	sum := sha256.Sum256(raw)
	b.addEncoded(sum, len(raw), data, packCodecBlocked)
	path, entries, e := b.Finish()
	if e != nil {
		t.Fatal(e)
	}
	info, _, e := statPackFile(path)
	if e != nil {
		t.Fatal(e)
	}
	st := &packState{packs: []packInfo{info}}
	loc := mkLocRec(&entries[0], 0, tierHot)
	return st, loc.loc(), raw, sum
}
func TestMA353LocalSpanExact(t *testing.T) {
	for _, log := range []uint8{12, 14, 16} {
		st, loc, raw, sum := ma353Fixture(t, log, maxPackedChunkBytes-11)
		w := &packWindows{}
		for _, v := range [][2]int64{{0, 1}, {255, 4000}, {16383, 2}, {64023, 8191}, {int64(len(raw) - 5), 10}} {
			off, n := v[0], v[1]
			end := min(int64(len(raw)), off+n)
			for _, window := range []*packWindows{nil, w} {
				got, base, e := st.readPackedSpan(sum, loc, off, n, nil, window)
				if e != nil || base > off || base+int64(len(got)) < end || !bytes.Equal(got[off-base:end-base], raw[off:end]) {
					t.Fatal(log, v, base, len(got), e)
				}
			}
		}
	}
}

var ma353Result []byte
var ma353Base int64

func BenchmarkMA353LocalSpan(b *testing.B) {
	for _, n := range []int{16 << 10, 64 << 10, maxPackedChunkBytes} {
		for _, log := range []uint8{12, 14} {
			if n <= 1<<log {
				continue
			}
			st, loc, raw, sum := ma353Fixture(b, log, n)
			for _, mode := range []string{"plain", "window"} {
				b.Run(fmt.Sprintf("%d/%d/%s", n, log, mode), func(b *testing.B) {
					var w *packWindows
					if mode == "window" {
						w = &packWindows{}
					}
					off := int64(n/2 - 513)
					b.ReportAllocs()
					for b.Loop() {
						var e error
						ma353Result, ma353Base, e = st.readPackedSpan(sum, loc, off, 4096, nil, w)
						if e != nil {
							b.Fatal(e)
						}
					}
					if !bytes.Equal(ma353Result[off-ma353Base:off-ma353Base+4096], raw[off:off+4096]) {
						b.Fatal("span mismatch")
					}
				})
			}
		}
	}
}
