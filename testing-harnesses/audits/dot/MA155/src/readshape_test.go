package main

import (
	"errors"
	"fmt"
	"testing"
)

// A separate un-timed diagnostic. Counts verified data presented repeatedly
// to sampling, not underlying storage bytes or candidate scratch memory.
func TestMA155ReadShape(t *testing.T) {
	for _, c := range cases155(t) {
		seen := map[[32]byte]int{}
		calls, rejected, bytesRepeated, bytesOK := 0, 0, 0, 0
		_ = trialbase155(c.batch, func(s [32]byte) ([]byte, error) {
			calls++
			if s == c.bad {
				rejected++
				return nil, errors.New("fixture unavailable")
			}
			x := c.data[s]
			if seen[s] > 0 {
				bytesRepeated += len(x)
			}
			bytesOK += len(x)
			seen[s]++
			return x, nil
		}, c.cap, nil)
		fmt.Printf("MA155READ %s calls=%d errors=%d unique_good=%d bytes_good=%d duplicate_bytes=%d\n", c.name, calls, rejected, len(seen), bytesOK, bytesRepeated)
	}
}
