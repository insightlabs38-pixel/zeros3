package main

import (
	"crypto/sha256"
	"encoding/binary"
	"testing"
)

// Q1: xdParseHeader bounded sizes as int64(v) > limit on uint64 fields, so a value of 2^63 or more wrapped negative
// and passed (object size, base size, frame span, frame payload length). FuzzXDeltaEnvelope found the base-size case
// (testdata/fuzz/FuzzXDeltaEnvelope/1a2e3e2bdea2f253); a wrapped payload length made xdLZRCRecode, the recode step
// of maintenance, panic with a slice bounds error. Valid envelopes never carry such sizes; the format is unchanged.

// xdRewriteHeader re-serializes a valid envelope's header with edit applied to the parsed fields.
func xdRewriteHeader(t *testing.T, blob []byte, edit func(size *uint64, bases []uint64, spans, plens []uint64)) []byte {
	t.Helper()
	h, more, err := xdParseHeader(blob)
	if err != nil || more || len(h.frames) < 2 {
		t.Fatal("seed envelope", err, more, len(h.frames))
	}
	size := uint64(h.size)
	bases, spans, plens := make([]uint64, len(h.bases)), make([]uint64, len(h.frames)), make([]uint64, len(h.frames))
	for i, b := range h.bases {
		bases[i] = uint64(b.Size)
	}
	for i, f := range h.frames {
		spans[i], plens[i] = uint64(f.span), uint64(f.plen)
	}
	edit(&size, bases, spans, plens)
	out := append([]byte{}, blob[:5]...)
	out = binary.AppendUvarint(out, size)
	out = append(out, h.sha[:]...)
	out = append(out, byte(len(h.bases)))
	for i, b := range h.bases {
		out = append(out, b.SHA[:]...)
		out = binary.AppendUvarint(out, bases[i])
	}
	out = binary.AppendUvarint(out, uint64(len(h.frames)))
	for i, f := range h.frames {
		out = binary.AppendUvarint(out, spans[i])
		out = append(out, f.mode)
		out = binary.AppendUvarint(out, plens[i])
	}
	return append(out, blob[h.hdrLen:]...)
}

func TestXDHeaderRejectsWrappedSizes(t *testing.T) {
	sa := genRandomBytes(7, 4<<10)
	srcs := []xdSrc{{sha256.Sum256(sa), sa}}
	blob, _, err := xdEncode(srcs, authVersion(sa, 5), 1<<10)
	mustOK(t, err)
	const wrap = uint64(1) << 63
	cases := map[string]func(size *uint64, bases []uint64, spans, plens []uint64){
		// lengths still sum to the payload size, so the envelope's total matches its length
		"payload length": func(_ *uint64, _ []uint64, _, p []uint64) { k := p[1] + 1; p[0] += k; p[1] -= k },
		"base size":      func(_ *uint64, b []uint64, _, _ []uint64) { b[0] += wrap },
		// spans still sum to the object size modulo 2^64
		"frame span":  func(_ *uint64, _ []uint64, s, _ []uint64) { k := s[1] + 1; s[0] += k; s[1] -= k },
		"object size": func(z *uint64, _ []uint64, s, _ []uint64) { *z += wrap; s[0] += wrap },
	}
	for name, edit := range cases {
		t.Run(name, func(t *testing.T) {
			bad := xdRewriteHeader(t, blob, edit)
			if _, _, err := xdParseHeader(bad); err == nil {
				t.Fatal("header with a wrapped size accepted")
			}
			func() {
				defer func() {
					if r := recover(); r != nil {
						t.Fatalf("xdLZRCRecode panicked: %v", r)
					}
				}()
				if _, err := xdRecodeFrames(bad, srcs, xdCoders{static: true, lzrc: true}, 0, 0); err == nil {
					t.Fatal("recode accepted a wrapped header")
				}
				authPieceEnds(bad)
			}()
		})
	}
	// the unmodified envelope still parses and recodes
	if _, err := xdRecodeFrames(xdRewriteHeader(t, blob, func(*uint64, []uint64, []uint64, []uint64) {}), srcs, xdCoders{static: true, lzrc: true}, 0, 0); err != nil {
		t.Fatal(err)
	}
}
