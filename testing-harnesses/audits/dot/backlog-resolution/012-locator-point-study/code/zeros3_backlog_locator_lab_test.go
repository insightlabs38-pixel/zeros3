//go:build backloglab && linux

package main

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func backlogLocatorDigest(i int) [32]byte {
	var data [8]byte
	binary.LittleEndian.PutUint64(data[:], uint64(i))
	return sha256.Sum256(data[:])
}
func backlogLocatorFixture(tb testing.TB, limit int) (*Store, [][32]byte) {
	tb.Helper()
	old := locResidentRecords
	locResidentRecords = limit
	tb.Cleanup(func() { locResidentRecords = old })
	dir := tb.TempDir()
	s, e := openStoreWith(dir, true, true, false)
	if e != nil {
		tb.Fatal(e)
	}
	if e = s.prepareTier(tierWarm); e != nil {
		tb.Fatal(e)
	}
	if e = s.ensureStoreFormat(storeFormatVersionTiers); e != nil {
		tb.Fatal(e)
	}
	const n, p = 8192, 512
	for base := 0; base < n; base += p {
		tr := tierHot
		if base/p%2 == 0 {
			tr = tierWarm
		}
		dest := tierPackDir(dir, tr)
		if e = os.MkdirAll(dest, 0755); e != nil {
			tb.Fatal(e)
		}
		b, e := s.newPackBuilder(tr, nil, p+32)
		if e != nil {
			tb.Fatal(e)
		}
		var data [8]byte
		insert := func(i int) { binary.LittleEndian.PutUint64(data[:], uint64(i)); b.Add(sha256.Sum256(data[:]), data[:]) }
		if base > 0 {
			for i := 0; i < 32; i++ {
				insert(i)
			}
		}
		for i := base; i < base+p; i++ {
			insert(i)
		}
		tmp, entries, e := b.Finish()
		if e != nil {
			tb.Fatal(e)
		}
		if _, e = verifyPackExact(tmp, entries, b.sum); e != nil {
			tb.Fatal(e)
		}
		if e = os.Rename(tmp, filepath.Join(dest, hex.EncodeToString(b.sum[:])+packFileSuffix)); e != nil {
			tb.Fatal(e)
		}
	}
	if e = s.Close(); e != nil {
		tb.Fatal(e)
	}
	s, e = openStoreWith(dir, true, true, false)
	if e != nil {
		tb.Fatal(e)
	}
	tb.Cleanup(func() { s.Close() })
	s.locMergeWait()
	if limit > 0 && s.LocatorStats().Runs == 0 {
		tb.Fatalf("expected a run: %+v", s.LocatorStats())
	}
	if limit == 0 && s.LocatorStats().Runs != 0 {
		tb.Fatal("unexpected persisted run")
	}
	sums := make([][32]byte, 2*n)
	for i := range sums {
		sums[i] = backlogLocatorDigest(i)
	}
	st := s.packSnap()
	for i, sum := range sums {
		want := st.best(&sum)
		got, ok := s.packLookup(sum)
		if ok != (i < n) || (want != nil) != ok || ok && want.loc() != got {
			tb.Fatalf("lookup mismatch %d", i)
		}
	}
	// Compare value result to the original best pointer on the same
	// immutable state after ordinary retirement selection.
	var gone []int32
	for i := range st.packs {
		if i%4 == 1 {
			gone = append(gone, int32(i))
		}
	}
	newer := st.withoutPacks(gone)
	for i, sum := range sums {
		want := newer.best(&sum)
		got, ok := newer.lookup(sum)
		if (want != nil) != ok || ok && want.loc() != got {
			tb.Fatalf("retired view mismatch %d", i)
		}
	}
	return s, sums
}

func BenchmarkBacklogLocatorPoint(b *testing.B) {
	for _, limit := range []int{0, 64} {
		b.Run(fmt.Sprintf("resident-limit-%d", limit), func(b *testing.B) {
			s, sums := backlogLocatorFixture(b, limit)
			for _, work := range []string{"hits", "misses", "mixed"} {
				b.Run(work, func(b *testing.B) {
					b.ReportAllocs()
					n := len(sums) / 2
					for i := 0; i < b.N; i++ {
						at := (i * 3391) & (n - 1)
						if work == "misses" || work == "mixed" && i%4 == 0 {
							at += n
						}
						if _, ok := s.packLookup(sums[at]); ok != (at < n) {
							b.Fatal("wrong hit")
						}
					}
				})
			}
		})
	}
}
