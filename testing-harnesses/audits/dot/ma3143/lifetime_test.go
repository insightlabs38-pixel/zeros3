package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"testing"
)

func TestMA3143DonorLifetime(t *testing.T) {
	type event struct {
		key   int
		needs bool
	}
	var D, R, M []event
	for i := range 64 {
		D = append(D, event{i, true})
	}
	for rep := range 8 {
		for i := range 8 {
			R = append(R, event{i, true})
			M = append(M, event{i, (i+rep)%3 != 0})
		}
	}
	for _, group := range []struct {
		name string
		e    []event
	}{{"disjoint", D}, {"repeated", R}, {"mixed healthy", M}} {
		stock := map[[32]byte][]byte{}
		candidate := ma3143DonorCache{remaining: map[string]int{}, data: map[[32]byte][]byte{}}
		var labels [64]string
		var keys [64][32]byte
		var donor [64][]byte
		for i := range keys {
			donor[i] = bytes.Repeat([]byte{byte(i)}, 32<<10+17*i)
			keys[i] = sha256.Sum256(donor[i])
			labels[i] = fmt.Sprintf("%x", keys[i])
		}
		for _, e := range group.e {
			candidate.remaining[labels[e.key]]++
		}
		loads := 0
		var peak int
		for _, e := range group.e {
			key := keys[e.key]
			d, keep := candidate.take(labels[e.key], key)
			if e.needs {
				a := stock[key]
				if (a == nil) != (d == nil) {
					t.Fatalf("%s donor work differs at %v", group.name, e)
				}
				if a == nil {
					a = donor[e.key]
					d = donor[e.key]
					stock[key] = a
					loads++
				}
				if sha256.Sum256(d) != key || !bytes.Equal(a, d) {
					t.Fatal("donor payload differs")
				}
				if keep {
					candidate.data[key] = d
				}
			}
			b := 0
			for _, held := range candidate.data {
				b += cap(held)
			}
			peak = max(peak, b)
		}
		if len(candidate.data)+len(candidate.remaining) != 0 {
			t.Fatal("donor outlived last verified usage")
		}
		t.Logf("MA3143_LANE shape=%q requests=%d donor_calls=%d peak_candidate_bytes=%d", group.name, len(group.e), loads, peak)
	}
	t.Log("MA3143 exact modeled donor sequence events=192")
}
