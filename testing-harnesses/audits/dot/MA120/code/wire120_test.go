package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
	"testing"
)

func TestMA120WholeNative(t *testing.T) {
	n := 0
	for _, a := range assets116(t) {
		var parts [][]byte
		r, e := repCLEncodeAt(a.f, bytes.NewReader(a.buf), repCLStreamConfig{Auto: 12, TempDir: t.TempDir(),
			Cut:  func(r io.ReaderAt, s []repIXSec) ([]int, error) { return repMCUnitCutAt(r, s, 4096) },
			Emit: func(q []byte) error { parts = append(parts, bytes.Clone(q)); return nil },
		})
		if e != nil {
			t.Fatal(a.name, e)
		}
		raw, e := repCLDecode(r.Meta, parts)
		if e != nil || !bytes.Equal(raw, a.buf) {
			t.Fatal(a.name, "inverse", e)
		}
		h := sha256.New()
		h.Write(binary.AppendUvarint(nil, uint64(len(r.Meta))))
		h.Write(r.Meta)
		for _, p := range parts {
			h.Write(binary.AppendUvarint(nil, uint64(len(p))))
			h.Write(p)
		}
		fmt.Printf("WIRE120\t%s\t%x\t%x\t%d\t%v\n", a.name, sha256.Sum256(raw), h.Sum(nil), len(parts), r.Stats)
		n++
	}
	t.Logf("%d full ordinary native encodes", n)
}
