package main

import (
	"bytes"
	"compress/zlib"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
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
		case 1:
			dec, _, e = hcLz4z3Decode(raw, each, hcLz4z3Limits{MaxDecoded: each})
		case 3:
			r := bytes.NewReader(raw)
			var z io.ReadCloser
			z, e = zlib.NewReader(r)
			if e == nil {
				dec, e = io.ReadAll(io.LimitReader(z, int64(each)+1))
				e = errors.Join(e, z.Close())
				if e == nil && r.Len() != 0 {
					e = fmt.Errorf("zlib stream tail")
				}
			}
		case 4:
			dec, e = arrayUnzstd(raw, int64(each))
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
func TestBacklogNativeB2BlockDecode2508(t *testing.T) {
	type row struct {
		Frame, Header, SHA                                                             string
		Chunk, Block, PayloadOffset, PayloadBytes, PlainBytes, Streams, Special, Codec int
		Virtual                                                                        bool
	}
	var doc struct {
		Payload, PayloadSHA string
		Rows                []row
	}
	b, e := os.ReadFile("/tmp/zs-resume/studies/2508/fixtures.json")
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
		t.Fatal("actual producer packet")
	}
	type result struct {
		decoded, opaque, zero, repeat, raw, split int
		bytes                                     int64
	}
	rs := map[string]*result{}
	for _, r := range doc.Rows {
		v := rs[r.Frame]
		if v == nil {
			v = &result{}
			rs[r.Frame] = v
		}
		h, e := hex.DecodeString(r.Header)
		if e != nil {
			t.Fatal(e)
		}
		if r.PayloadOffset < 0 || r.PayloadBytes < 0 || r.PayloadOffset > len(p) || r.PayloadBytes > len(p)-r.PayloadOffset {
			t.Fatal("packet geometry")
		}
		payload := p[r.PayloadOffset : r.PayloadOffset+r.PayloadBytes]
		got, streams, e := b2DecodeBlock2508(h, payload, r.Block, r.PlainBytes)
		if errors.Is(e, errB2Unsupported2508) && r.Codec == 0 && r.Special == 0 && h[2]&2 == 0 {
			v.opaque++
			continue
		}
		if e != nil {
			t.Fatalf("%s chunk=%d block=%d codec=%d header=%x: %v", r.Frame, r.Chunk, r.Block, r.Codec, h, e)
		}
		if fmt.Sprintf("%x", sha256.Sum256(got)) != r.SHA || len(got) != r.PlainBytes || streams != r.Streams {
			t.Fatalf("actual native selected block differs %s chunk=%d block=%d streams=%d/%d", r.Frame, r.Chunk, r.Block, streams, r.Streams)
		}
		v.decoded++
		v.bytes += int64(len(got))
		if r.Special == 1 {
			v.zero++
		}
		if r.Special == 3 {
			v.repeat++
		}
		if h[2]&2 != 0 {
			v.raw++
		}
		if streams > 1 {
			v.split++
		}
	}
	var dec, opaque int
	for name, v := range rs {
		dec += v.decoded
		opaque += v.opaque
		t.Logf("actual producer=%s native exact=%d unsupported=%d zero=%d repeat=%d memcpy=%d split=%d plainBytes=%d", name, v.decoded, v.opaque, v.zero, v.repeat, v.raw, v.split, v.bytes)
	}
	if dec+opaque != len(doc.Rows) || dec < 400 || opaque == 0 {
		t.Fatal("actual selection coverage", dec, opaque, len(doc.Rows))
	}
	t.Logf("actual total native block exact=%d explicitly unsupported=%d", dec, opaque)
}
