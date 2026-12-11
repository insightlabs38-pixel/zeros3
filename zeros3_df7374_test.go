package main

import (
	"bytes"
	"compress/flate"
	"fmt"
	"hash/crc32"
	"io"
	"math/rand/v2"
	"testing"
)

// DF73-74 integration: sealed journal blocks decode with the DF74 inflater.
// The previous decoder (compress/flate, exactly logLen bytes, then EOF, then
// the CRC) is the reference, with one rule added: the stream must end at the
// end of the indexed bytes (the DF19/DF74 decoder refuses bytes after the
// final block; compress/flate ignored them). No writer produces such a block:
// the index records exactly the writer's bytes, and the segment's SHA-256 is
// verified before any block is read. Every other block gets the same decision
// and the same bytes.
func df7374RefSealBlock(comp []byte, e sealIndexEntry) ([]byte, bool) {
	br := bytes.NewReader(comp) // an io.ByteReader: flate reads no further than the stream
	zr := flate.NewReader(br)
	defer zr.Close()
	out := make([]byte, e.logLen)
	if _, err := io.ReadFull(zr, out); err != nil {
		return nil, false
	}
	var one [1]byte
	if k, err := zr.Read(one[:]); k != 0 || err != io.EOF || br.Len() != 0 {
		return nil, false
	}
	return out, crc32.Checksum(out, castagnoliTable) == e.crc
}

func TestDF7374SealBlockDecodeMatchesReference(t *testing.T) {
	r := rand.New(rand.NewPCG(7374, 1))
	checked, refused := 0, 0
	for i := range 300 {
		// Journal-like logical bytes: frames of JSON and compact payloads.
		var logical bytes.Buffer
		for logical.Len() < 1+r.IntN(300<<10) {
			fmt.Fprintf(&logical, `ZSJ1{"bucket":"b%d","key":"dir/%08d","etag":"%032x"}`, r.IntN(3), r.IntN(1e6), r.Uint64())
			if r.IntN(4) == 0 {
				var raw [48]byte
				for k := range raw {
					raw[k] = byte(r.Uint32())
				}
				logical.Write(raw[:])
			}
		}
		data := logical.Bytes()
		var comp bytes.Buffer
		fw, _ := flate.NewWriter(&comp, []int{0, 1, sealFlateLevel, 9, flate.HuffmanOnly}[i%5])
		fw.Write(data)
		fw.Close()
		e := sealIndexEntry{logLen: int64(len(data)), crc: crc32.Checksum(data, castagnoliTable)}
		variants := [][]byte{comp.Bytes()}
		for range 12 {
			d := bytes.Clone(comp.Bytes())
			switch r.IntN(3) {
			case 0:
				d[r.IntN(len(d))] ^= byte(1 << r.IntN(8))
			case 1:
				d = d[:r.IntN(len(d))]
			default:
				d = append(d, byte(r.Uint32()))
			}
			variants = append(variants, d)
		}
		for v, d := range variants {
			for _, le := range []sealIndexEntry{e, {logLen: e.logLen - 1, crc: e.crc}, {logLen: e.logLen + 1, crc: e.crc}} {
				if le.logLen < 0 {
					continue
				}
				want, ok := df7374RefSealBlock(d, le)
				got, err := inflateSealBlockInto(nil, d, le, "t")
				if ok != (err == nil) || ok && !bytes.Equal(got, want) {
					t.Fatalf("case %d variant %d len %d: reference ok=%v, new err=%v", i, v, le.logLen, ok, err)
				}
				checked++
				if !ok {
					refused++
				}
			}
		}
	}
	t.Logf("%d decodes, %d refused by both", checked, refused)
}
