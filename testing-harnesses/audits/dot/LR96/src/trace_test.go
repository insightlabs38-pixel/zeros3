package main

import (
	"bytes"
	"fmt"
	"testing"
)

func TestLR96MatchProfiles(t *testing.T) {
	for _, x := range shapes158(t) {
		q := trace196{}
		m := x.model
		dst := make([]byte, len(x.input))
		if e := lzrcTrace196(dst, x.dict, x.stream, &m, &q); e != nil || !bytes.Equal(dst, x.input) {
			t.Fatalf("fixture parity %v", e)
		}
		fmt.Printf("LR96PROFILE %s %d %d %+v\n", x.name, len(x.input), len(x.stream), q)
	}
}
