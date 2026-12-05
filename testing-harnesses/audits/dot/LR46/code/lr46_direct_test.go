// This file qualifies the independently applicable direct-flat patch. Do not
// include it with the prepared-cache experiment unless also applying that patch.
package main

import (
	"math/rand"
	"testing"
)

func TestLR46DirectFlat(t *testing.T) {
	rr := rand.New(rand.NewSource(9942))
	for i := 0; i < 8192; i++ {
		var freq []uint16
		switch {
		case i == 0:
			freq = make([]uint16, ncNumcoreNRCSyms)
		case i < ncNumcoreNRCSyms:
			freq = make([]uint16, ncNumcoreNRCSyms)
			freq[i] = ncNumcore_ransM
		default:
			c := make([]uint32, ncNumcoreNRCSyms)
			for j := range c {
				if rr.Intn(4) != 0 {
					c[j] = uint32(rr.Intn(10000))
				}
			}
			freq = ncNumcore_normFreqs(c)
			switch i % 4 {
			case 2:
				freq[rr.Intn(len(freq))] += 4
			case 3:
				for j := range freq {
					if freq[j] != 0 {
						freq[j]--
						break
					}
				}
			}
		}
		var newTable [ncNumcore_ransM]uint32
		// A table reused as scratch must match even for an unused context.
		for j := range newTable {
			newTable[j] = ^uint32(0)
		}
		err := ncNumcore_nrcFlatten(freq, &newTable)
		old, oldErr := ncNumcore_newTab(freq)
		if (err == nil) != (oldErr == nil) {
			t.Fatalf("validation differs on table %d: %v / %v", i, err, oldErr)
		}
		if oldErr != nil {
			continue
		}
		for slot, sy := range old.dec {
			want := uint32(old.freq[sy])<<19 | (uint32(slot)-uint32(old.start[sy]))<<7 | uint32(sy)
			// An empty native table is decoded as zero-frequencies whose
			// bias is still the slot. That must be preserved even if unused.
			if newTable[slot] != want {
				t.Fatalf("case %d slot %d: got %x want %x", i, slot, newTable[slot], want)
			}
		}
	}
}
