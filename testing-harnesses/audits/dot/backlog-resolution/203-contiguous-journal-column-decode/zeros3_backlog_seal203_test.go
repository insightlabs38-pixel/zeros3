package main

import (
	"bytes"
	"compress/flate"
	"encoding/binary"
	"fmt"
	"io"
	"runtime"
	"testing"
	"time"
)

// Reference exact inverse over the same experimental 201 representation.
// Build slices directly into the final contiguous journal byte buffer rather
// than allocating a separate header and payload per row and copying again.
func seal203Inverse(b []byte, mode string) ([]byte, error) {
	v, n := binary.Uvarint(b)
	if n <= 0 || v == 0 || v > sealBlockTarget/(journalHeaderSize+4) {
		return nil, fmt.Errorf("frame count")
	}
	b = b[n:]
	nr := int(v)
	if len(b) < nr*(journalHeaderSize+4) {
		return nil, io.ErrUnexpectedEOF
	}
	head := b[:nr*journalHeaderSize]
	crc := b[nr*journalHeaderSize : nr*(journalHeaderSize+4)]
	payload := b[nr*(journalHeaderSize+4):]
	out := make([]byte, len(b))
	rs := make([]seal201Frame, nr)
	at := 0
	for i := range rs {
		if len(out)-at < journalHeaderSize+4 {
			return nil, io.ErrUnexpectedEOF
		}
		h := out[at : at+journalHeaderSize]
		for j := range h {
			h[j] = head[j*nr+i]
		}
		k := int(binary.BigEndian.Uint32(h[16:20]))
		if k > len(out)-at-journalHeaderSize-4 {
			return nil, io.ErrUnexpectedEOF
		}
		p := out[at+journalHeaderSize : at+journalHeaderSize+k]
		c := out[at+journalHeaderSize+k : at+journalHeaderSize+k+4]
		copy(c, crc[i*4:i*4+4])
		rs[i] = seal201Frame{h, p, c}
		at += journalHeaderSize + k + 4
	}
	if at != len(out) {
		return nil, fmt.Errorf("payload count")
	}
	if mode == "headers" {
		for _, r := range rs {
			k := len(r.payload)
			copy(r.payload, payload[:k])
			payload = payload[k:]
		}
	} else {
		g, ks := seal201Groups(rs)
		for _, k := range ks {
			rows := g[k]
			if len(rows) >= 8 && k.n <= 1024 {
				for c := 0; c < k.n; c++ {
					for _, i := range rows {
						rs[i].payload[c] = payload[0]
						payload = payload[1:]
					}
				}
			} else {
				for _, i := range rows {
					copy(rs[i].payload, payload[:k.n])
					payload = payload[k.n:]
				}
			}
		}
	}
	if len(payload) != 0 {
		return nil, fmt.Errorf("payload count")
	}
	return out, nil
}
func TestBacklogSeal203Decode(t *testing.T) {
	for _, mode := range []string{"overwrite", "mixed", "longkeys"} {
		t.Run(mode, func(t *testing.T) {
			s, e := OpenStore(t.TempDir())
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			if e = s.CreateBucket("b"); e != nil {
				t.Fatal(e)
			}
			for i := 0; i < 4096; i++ {
				k := fmt.Sprintf("series/%04d", i%256)
				if mode == "longkeys" {
					k = fmt.Sprintf("project/%02d/series/%04d/table/version-%06d", i%13, i%256, i%16)
				}
				if mode == "mixed" && i%7 == 0 {
					if e = s.DeleteObject("b", k); e != nil && e != errNoSuchKey {
						t.Fatal(e)
					}
					continue
				}
				b := []byte(fmt.Sprintf("{\"measurement\":%d,\"unit\":\"bytes\"}", i%53))
				if _, e = seal199Put(s, "b", k, b, "application/json", map[string]string{"cycle": fmt.Sprint(i % 4)}); e != nil {
					t.Fatal(e)
				}
			}
			end, _ := s.journalEnd()
			raw := make([]byte, end)
			n, e := s.journal.log.ReadAt(raw, 0)
			if n != len(raw) || (e != nil && e != io.EOF) {
				t.Fatal(n, e)
			}
			rows, e := seal201Rows(raw)
			if e != nil {
				t.Fatal(e)
			}
			var blocks [][]seal201Frame
			j, blockN := 0, 0
			for i, r := range rows {
				k := len(r.header) + len(r.payload) + len(r.crc)
				if blockN > 0 && blockN+k > sealBlockTarget {
					blocks = append(blocks, rows[j:i])
					j = i
					blockN = 0
				}
				blockN += k
			}
			if j < len(rows) {
				blocks = append(blocks, rows[j:])
			}
			type block struct{ raw, plain, coded []byte }
			var data []block
			for _, rs := range blocks {
				var orig []byte
				for _, r := range rs {
					orig = append(orig, r.header...)
					orig = append(orig, r.payload...)
					orig = append(orig, r.crc...)
				}
				compress := func(src []byte) []byte {
					var b bytes.Buffer
					w, e := flate.NewWriter(&b, 6)
					if e != nil {
						t.Fatal(e)
					}
					if _, e = w.Write(src); e != nil {
						t.Fatal(e)
					}
					if e = w.Close(); e != nil {
						t.Fatal(e)
					}
					return b.Bytes()
				}
				data = append(data, block{orig, compress(orig), compress(seal201Transform(rs, "typed-columns"))})
			}
			for rep := 0; rep < 6; rep++ {
				variants := []string{"plain", "original", "contiguous"}
				for i := range variants {
					variant := variants[(rep+i)%len(variants)]
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					start := time.Now()
					for range 12 {
						for _, d := range data {
							src := d.coded
							if variant == "plain" {
								src = d.plain
							}
							r := flate.NewReader(bytes.NewReader(src))
							got, e := io.ReadAll(r)
							r.Close()
							if e != nil {
								t.Fatal(e)
							}
							switch variant {
							case "original":
								got, e = seal201Inverse(got, "typed-columns")
							case "contiguous":
								got, e = seal203Inverse(got, "typed-columns")
							}
							if e != nil || !bytes.Equal(got, d.raw) {
								t.Fatal("exact bytes", e)
							}
						}
					}
					wall := time.Since(start)
					runtime.ReadMemStats(&b)
					t.Logf("mode=%s variant=%s rep=%d raw=%d blocks=%d dec_wall=%s alloc_bytes=%d allocations=%d", mode, variant, rep, len(raw), len(data), wall, b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs)
				}
			}
			p, e := s.Verify(true)
			if e != nil || !p.OK() {
				t.Fatal(e, p.Issues)
			}
		})
	}
}
