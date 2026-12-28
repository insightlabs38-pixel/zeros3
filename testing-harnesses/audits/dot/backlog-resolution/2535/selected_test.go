package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"testing"
)

var errB2Unsupported2508 = errors.New("unsupported regular Blosc2 block representation")

func b2DecodeBlock2508(h, p []byte, ordinal, want int) ([]byte, int, error) {
	bad := func() ([]byte, int, error) { return nil, 0, fmt.Errorf("invalid observed Blosc2 block geometry") }
	if len(h) != 32 || h[0] != 5 || h[1] != 1 || h[2]&5 != 5 || h[3] == 0 || h[31]&0x8f != 0 || h[30]&1 != 0 {
		return nil, 0, errB2Unsupported2508
	}
	ts := int(h[3])
	n, bs, cb := int(binary.LittleEndian.Uint32(h[4:])), int(binary.LittleEndian.Uint32(h[8:])), int(binary.LittleEndian.Uint32(h[12:]))
	if n <= 0 || bs <= 0 || bs > n || cb < 32 || ordinal < 0 || ordinal >= (n+bs-1)/bs || want != min(bs, n-ordinal*bs) || want <= 0 || want%ts != 0 {
		return bad()
	}
	sp := int((h[31] >> 4) & 7)
	if sp != 0 {
		out := make([]byte, want)
		switch sp {
		case 1:
			if len(p) != 0 {
				return bad()
			}
		case 3:
			if len(p) != ts {
				return bad()
			}
			for i := 0; i < len(out); i += ts {
				copy(out[i:], p)
			}
		default:
			return nil, 0, errB2Unsupported2508
		}
		return out, 0, nil
	}
	if h[2]&2 != 0 {
		if cb != 32+n || len(p) != want {
			return bad()
		}
		return bytes.Clone(p), 0, nil
	}
	if h[2]&8 != 0 {
		return nil, 0, errB2Unsupported2508
	}
	for i := 16; i < 22; i++ {
		if h[i] > 2 || h[i+8] != 0 {
			return nil, 0, errB2Unsupported2508
		}
	}
	splits := 1
	if h[2]&16 == 0 && want == bs {
		splits = ts
	}
	if want%splits != 0 {
		return bad()
	}
	each := want / splits
	out := make([]byte, want)
	at := 0
	for i := 0; i < splits; i++ {
		if len(p)-at < 4 {
			return bad()
		}
		z := int64(int32(binary.LittleEndian.Uint32(p[at:])))
		at += 4
		dst := out[i*each : (i+1)*each]
		switch {
		case z == 0:
			continue
		case z < 0:
			if -z > 255 || at >= len(p) || p[at] != 1 {
				return nil, 0, errB2Unsupported2508
			}
			at++
			for j := range dst {
				dst[j] = byte(-z)
			}
			continue
		}
		if z > int64(len(p)-at) {
			return bad()
		}
		raw := p[at : at+int(z)]
		at += int(z)
		if int(z) == each {
			copy(dst, raw)
			continue
		}
		var dec []byte
		var e error
		switch h[2] >> 5 {
		case 0:
			dec = make([]byte, each)
			e = decodeBloscLZ2532(dec, raw)
		default:
			return nil, 0, errB2Unsupported2508
		}
		if e != nil || len(dec) != each {
			return nil, 0, fmt.Errorf("native codec %d: %v, exact length %d/%d", h[2]>>5, e, len(dec), each)
		}
		copy(dst, dec)
	}
	if at != len(p) {
		return bad()
	}
	for i := 21; i >= 16; i-- {
		switch h[i] {
		case 0:
			continue
		case 1:
			if ts == 1 {
				continue
			}
			b := make([]byte, len(out))
			elems := len(out) / ts
			for j := 0; j < ts; j++ {
				for k := 0; k < elems; k++ {
					b[k*ts+j] = out[j*elems+k]
				}
			}
			copy(b[elems*ts:], out[elems*ts:])
			out = b
		case 2:
			b := make([]byte, len(out))
			g := len(out) / ts / 8
			for j := 0; j < ts; j++ {
				for bit := 0; bit < 8; bit++ {
					for q := 0; q < g; q++ {
						v := out[(j*8+bit)*g+q]
						for k := 0; k < 8; k++ {
							b[(q*8+k)*ts+j] |= (v >> k & 1) << bit
						}
					}
				}
			}
			copy(b[g*8*ts:], out[g*8*ts:])
			out = b
		}
	}
	return out, splits, nil
}
func TestBacklogB2BloscLZ2535(t *testing.T) {
	type row struct {
		Frame, Header, SHA                                                             string
		Chunk, Block, PayloadOffset, PayloadBytes, PlainBytes, Streams, Special, Codec int
		Virtual                                                                        bool
	}
	for _, file := range []string{"/tmp/zs-resume/studies/2508/fixtures.json", "fixtures.json"} {
		var doc struct {
			Payload, PayloadSHA string
			Rows                []row
		}
		b, e := os.ReadFile(file)
		if e != nil {
			t.Fatal(e)
		}
		if e = json.Unmarshal(b, &doc); e != nil {
			t.Fatal(e)
		}
		p, e := os.ReadFile(doc.Payload)
		if e != nil {
			t.Fatal(e)
		}
		if fmt.Sprintf("%x", sha256.Sum256(p)) != doc.PayloadSHA {
			t.Fatal("producer packet pin")
		}
		counts := map[string]int{}
		var decoded, coded int
		for _, r := range doc.Rows {
			if r.Codec != 0 {
				continue
			}
			h, e := hex.DecodeString(r.Header)
			if e != nil {
				t.Fatal(e)
			}
			got, streams, e := b2DecodeBlock2508(h, p[r.PayloadOffset:r.PayloadOffset+r.PayloadBytes], r.Block, r.PlainBytes)
			if e != nil {
				t.Fatalf("actual row %+v: %v", r, e)
			}
			if fmt.Sprintf("%x", sha256.Sum256(got)) != r.SHA || len(got) != r.PlainBytes || streams != r.Streams {
				t.Fatalf("actual row differs %+v streams=%d", r, streams)
			}
			counts[r.Frame]++
			decoded += len(got)
			coded += r.PayloadBytes
		}
		t.Logf("actual %s decoded=%d coded=%d by frame=%v", file, decoded, coded, counts)
	}
}
