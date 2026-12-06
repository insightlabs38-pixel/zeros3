package main

import (
	"bytes"
	"errors"
	"os"
	"testing"
)

func TestLR59GroupingIsNotGenericReplacement(t *testing.T) {
	// Just a stand-in for a source whose read handle closes after the first
	// request. The group's larger first request cannot observe a later close.
	b := bytes.Repeat([]byte{0x55}, 32)
	groups := []lr59Extent{{1, 0, 8}, {1, 8, 8}, {1, 16, 8}}
	a := &lr59FaultMeter{inner: bytes.NewReader(b), at: 2}
	for i, ext := range groups {
		_, e := lr59Stock(a, ext, make([]byte, 64))
		if i == 1 {
			if !errors.Is(e, os.ErrClosed) {
				t.Fatal("expected second read control", e)
			}
			break
		}
		if e != nil {
			t.Fatal(e)
		}
	}
	c := &lr59FaultMeter{inner: bytes.NewReader(b), at: 2}
	out := make([][32]byte, len(groups))
	n, e := lr59Batch(c, groups, 64, 0, out)
	if e != nil || n != 1 || c.calls != 1 {
		t.Fatal("unexpected experimental grouping", e, n, c.calls)
	}
	t.Log("grouped read is not interchangeable with original mutable/faulting ReaderAt")
}
