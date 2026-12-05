package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"testing"
)

func ma83MakeExplicit(t *testing.T, v, p []byte) ([]byte, int) {
	d, e := hcLz4z3_parseDescriptor(v)
	if e != nil {
		t.Fatal(e)
	}
	rec := binary.AppendUvarint([]byte{1}, uint64(d.hl))
	rec = append(rec, v[:d.hl]...)
	pos, off, ns := d.hl, 0, 0
	var blocks []byte
	for {
		sz := binary.LittleEndian.Uint32(v[pos:])
		pos += 4
		if sz == 0 {
			break
		}
		raw := sz>>31 == 1
		n := int(sz & 0x7fffffff)
		src := v[pos : pos+n]
		pos += n
		tag := byte(0)
		if raw {
			tag = 1
		}
		if d.bcks {
			if c := binary.LittleEndian.Uint32(v[pos:]); c != hcLz4z3XXH32(src, 0) {
				t.Fatal("reference block checksum mismatch")
			}
			pos += 4
		}
		blocks = append(blocks, tag)
		if raw {
			blocks = binary.AppendUvarint(blocks, uint64(n))
			off += n
		} else {
			hist := p[max(0, off-hcLz4z3_maxOff):off]
			decoded, seq, e := hcLz4z3DecodeH(src, hist, -1, hcLz4z3Limits{})
			if e != nil || !bytes.Equal(decoded, p[off:off+len(decoded)]) {
				t.Fatal("reference history", e)
			}
			n = len(decoded)
			blocks = binary.AppendUvarint(blocks, uint64(n))
			blocks = append(blocks, (hcLz4z3Recipe{Kind: hcLz4z3KindExplicit, Seqs: seq}).Marshal()...)
			off += n
		}
		ns++
	}
	rec = binary.AppendUvarint(rec, uint64(ns))
	rec = append(rec, blocks...)
	footer := byte(0)
	if d.ccks {
		footer = 1
	}
	rec = append(rec, footer, 0, 0)
	return rec, ns
}
func TestMA83WindowAllExplicit(t *testing.T) {
	v, p := ma83Read(t, "checker.63391.ext9.lz4"), ma83Read(t, "checker.plain")
	rec, ns := ma83MakeExplicit(t, v, p)

	var out bytes.Buffer
	if e := hcLz4z3ReplayFrames(&out, rec, bytes.NewReader(p), hcLz4z3Limits{}); e != nil || !bytes.Equal(out.Bytes(), v) {
		t.Fatal("explicit-only recipe", e)
	}
	fmt.Printf("explicit-only linked control %d blocks: full original compressed bytes verified\n", ns)
}
