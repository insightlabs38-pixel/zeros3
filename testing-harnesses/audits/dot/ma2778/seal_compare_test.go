package main

import (
	"encoding/binary"
	"os"
	"slices"
	"testing"
)

func TestMA2778LiveSealComparison(t *testing.T) {
	src := os.Getenv("MA2778_SEALS")
	if src == "" {
		t.Skip("frozen valid objects only")
	}
	checked := 0
	for _, path := range b9Groups(t, src) {
		f, e := os.Open(path)
		mustOK(t, e)
		fi, e := f.Stat()
		mustOK(t, e)
		d, e := os.ReadFile(path)
		mustOK(t, e)
		if len(d) < 16 {
			t.Fatal("unexpected empty group")
		}
		q := binary.LittleEndian.Uint64(d[8:16])
		expected, _, sealed, damaged := agScan(d, q, agHeaderLen)
		if len(damaged) != 0 {
			t.Fatal("unexpected frozen group damage")
		}
		if sealed {
			if len(expected) == 0 {
				t.Fatal("unexpected empty sealed group", q)
			}
			cases := [][]agEnt{expected, expected[:len(expected)-1], slices.Clone(expected)}
			last := cases[2]
			last[len(last)-1].loc.seq++
			for i, hold := range cases {
				p, _, ok := agReadSeal(f, q, fi.Size())
				want := ok && slices.Equal(p, hold)
				got, _, valid := agReadSealCompare(f, q, fi.Size(), &hold)
				if valid != want || got != nil || want != (i == 0) {
					t.Fatal("ordinary expected-frame comparison changed", q, i, want, valid)
				}
			}
			checked++
		}
		mustOK(t, f.Close())
	}
	if checked < 4 {
		t.Fatal("too few frozen seals for exact control", checked)
	}
	t.Logf("MA2778 checked=%d existing valid seals, equality plus two in-memory roster controls", checked)
}
