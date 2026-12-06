package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"testing"
)

// Existing reference semantics are the oracle, including missing, ambiguous
// and truncated input. All inputs are test identities and test token buffers.
func TestLR61DirectoryProof(t *testing.T) {
	var count int
	for _, n := range []int{511, 512, 8192, 65535, 65536} {
		ids := make([]repIXIdentity, n)
		var x uint64 = 0xdeadbeef01234567
		next := func() uint64 { x ^= x << 13; x ^= x >> 7; x ^= x << 17; return x }
		for i := range ids {
			for j := 0; j < 32; j += 8 {
				binary.LittleEndian.PutUint64(ids[i][j:], next())
			}
			if i%127 == 5 {
				ids[i] = ids[i-1]
			}
			if i%127 == 6 {
				copy(ids[i][:3], ids[i-1][:3])
			}
		}
		for k := 2; k <= 4; k++ {
			p := repIXNewPrefixIndex(ids, k)
			ds := []repDXreplayDirectory{
				repDXnewReplayDirectory(p, n*k+4096, "rank"),
				repDXnewReplayDirectory(p, n*k+4096, "wide"),
				repDXnewReplayDirectory(p, n*k+4096, "thin"),
				repDXnewReplayDirectory(p, 0, "rank"),
			}
			cmp := func(b []byte) {
				t.Helper()
				want, wr, we := p.Get(b)
				for j := range ds {
					got, gr, ge := ds[j].get(b)
					if want != got || !bytes.Equal(wr, gr) || (wr == nil) != (gr == nil) || fmt.Sprint(we) != fmt.Sprint(ge) {
						t.Fatalf("n=%d k=%d dir=%d input=%x want %d(%x %v) got %d(%x %v)", n, k, j, b, want, wr, we, got, gr, ge)
					}
				}
				count++
			}
			if k == 2 {
				var b [2]byte
				for j := 0; j < 1<<16; j++ {
					binary.BigEndian.PutUint16(b[:], uint16(j))
					cmp(b[:])
				}
			}
			var scratch [48]byte
			for j := 0; j < 16384; j++ {
				i := int(next() % uint64(n))
				copy(scratch[:], ids[i][:])
				binary.LittleEndian.PutUint64(scratch[32:], next())
				w := min(32, int(p.widths[i]))
				cmp(scratch[:w])
				cmp(scratch[:w-1])
				cmp(scratch[:40])
				binary.LittleEndian.PutUint64(scratch[:], next())
				cmp(scratch[:k+int(next()%4)])
			}
		}
	}
	t.Logf("proof_cases=%d differential_lanes=4", count)
}
