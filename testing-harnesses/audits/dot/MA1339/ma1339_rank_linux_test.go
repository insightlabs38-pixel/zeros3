package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"testing"
)

func TestMA1339DuplicateSourceProbe(t *testing.T) {
	_, s := mustCreateLocalStore(t)
	defer s.Close()
	keep := map[string]bool{}
	add := func(i int) []byte {
		b := df72Text(i, 8<<10)
		sum := sha256.Sum256(b)
		keep[hex.EncodeToString(sum[:])] = true
		return b
	}
	var shared [][]byte
	for i := range 32 {
		shared = append(shared, add(i))
	}
	sets := [][2][][]byte{
		{append(append([][]byte(nil), shared...), add(101)), append(append([][]byte(nil), shared...), add(102))},
	}
	for _, set := range sets {
		// Same data in two independently sealed packs is a regular
		// maintenance state; each also owns a distinct live chunk.
		pa, _ := fb07AddRawPack(t, s, set[0]...)
		pb, _ := fb07AddRawPack(t, s, set[1]...)
		if pa.id == pb.id {
			t.Fatal("same physical pack")
		}
		live := liveSetFromMap(keep)
		us := s.packUsagesLive(live)
		if len(us) != 2 {
			t.Fatal("not two real packs", len(us))
		}
		different := 0
		for _, u := range us {
			const occupiedBytes = 33 * (8 << 10)
			if u.LiveLogicalBytes < occupiedBytes {
				different++
			}
			if u.LiveLogicalBytes == 0 {
				t.Fatal("candidate should own a distinct live chunk")
			}
			for _, limit := range []int64{4 << 10, 24 << 10, 128 << 10, rawPassSampleBytes} {
				old := newRawSampler(s.packSnap(), live, 0)
				next := newRawSampler(s.packSnap(), live, 0)
				a, ea := old.saving(u, limit)
				b, scans, eb := next.ma1336StreamSaving(u, limit)
				old.close()
				next.close()
				if a != b || old.read != next.read || fmt.Sprint(ea) != fmt.Sprint(eb) {
					t.Fatal("live total fallback changed estimate", a, b, ea, eb, old.read, next.read)
				}
				t.Logf("MA1339 primary=%d physical_live=%d limit=%d read=%d estimate=%.6f scans=%d", u.LiveLogicalBytes, occupiedBytes, limit, next.read, b, scans)
			}
		}
		if different == 0 {
			t.Fatal("no duplicate-live mass difference exercised")
		}
	}
}
