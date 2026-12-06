package main

import (
	"bytes"
	"encoding/binary"
	"errors"
	"io"
	"testing"
)

func TestMA175TransportBounds(t *testing.T) {
	header := func(logical, stored uint32, codec byte) []byte {
		var h [9]byte
		binary.BigEndian.PutUint32(h[:4], logical)
		binary.BigEndian.PutUint32(h[4:8], stored)
		h[8] = codec
		return h[:]
	}
	for _, c := range []struct {
		label string
		b     []byte
	}{
		{"bad codec", header(10, 2, 2)}, {"out of bound", header(32769, 3, 1)},
		{"short raw", append(header(7, 7, 0), []byte("abc")...)},
		{"short header", header(4, 4, 0)[:4]},
		{"bad decoded length", append(header(10, 3, 1), []byte{0, 0, 0}...)},
	} {
		t.Run(c.label, func(t *testing.T) {
			r := &metaBlockReader175{src: bytes.NewReader(c.b)}
			if _, e := io.ReadAll(r); !errors.Is(e, errBundleCorrupt) {
				t.Fatal(e)
			}
		})
	}
}
