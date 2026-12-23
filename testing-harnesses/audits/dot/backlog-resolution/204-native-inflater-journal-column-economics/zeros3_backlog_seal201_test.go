package main

import (
	"bytes"
	"compress/flate"
	"encoding/binary"
	"fmt"
	"io"
	"sort"
	"testing"
	"time"
)

type seal201Frame struct{ header, payload, crc []byte }

func seal201Rows(b []byte) ([]seal201Frame, error) {
	var out []seal201Frame
	for len(b) > 0 {
		if len(b) < journalHeaderSize+4 {
			return nil, io.ErrUnexpectedEOF
		}
		n := int(binary.BigEndian.Uint32(b[16:20]))
		if n > len(b)-journalHeaderSize-4 {
			return nil, io.ErrUnexpectedEOF
		}
		k := journalHeaderSize + n
		out = append(out, seal201Frame{b[:journalHeaderSize], b[journalHeaderSize:k], b[k : k+4]})
		b = b[k+4:]
	}
	return out, nil
}

type seal201Key struct {
	kind byte
	n    int
}

func seal201Groups(rs []seal201Frame) (map[seal201Key][]int, []seal201Key) {
	g := map[seal201Key][]int{}
	for i, r := range rs {
		k := seal201Key{r.header[6], len(r.payload)}
		g[k] = append(g[k], i)
	}
	ks := make([]seal201Key, 0, len(g))
	for k := range g {
		ks = append(ks, k)
	}
	sort.Slice(ks, func(i, j int) bool {
		if ks[i].kind != ks[j].kind {
			return ks[i].kind < ks[j].kind
		}
		return ks[i].n < ks[j].n
	})
	return g, ks
}

// Reference archival transform: every byte remains recoverable. Only used
// on actual bounded native journal blocks, not installed as a native format.
func seal201Transform(rs []seal201Frame, mode string) []byte {
	b := binary.AppendUvarint(nil, uint64(len(rs)))
	for c := 0; c < journalHeaderSize; c++ {
		for _, r := range rs {
			b = append(b, r.header[c])
		}
	}
	for _, r := range rs {
		b = append(b, r.crc...)
	}
	if mode == "headers" {
		for _, r := range rs {
			b = append(b, r.payload...)
		}
		return b
	}
	g, ks := seal201Groups(rs)
	for _, k := range ks {
		rows := g[k]
		if len(rows) >= 8 && k.n <= 1024 {
			for c := 0; c < k.n; c++ {
				for _, i := range rows {
					b = append(b, rs[i].payload[c])
				}
			}
		} else {
			for _, i := range rows {
				b = append(b, rs[i].payload...)
			}
		}
	}
	return b
}
func seal201Inverse(b []byte, mode string) ([]byte, error) {
	v, n := binary.Uvarint(b)
	if n <= 0 || v > sealBlockTarget/(journalHeaderSize+4) || v == 0 {
		return nil, fmt.Errorf("frame count")
	}
	b = b[n:]
	nr := int(v)
	if len(b) < nr*(journalHeaderSize+4) {
		return nil, io.ErrUnexpectedEOF
	}
	rs := make([]seal201Frame, nr)
	for i := range rs {
		rs[i].header = make([]byte, journalHeaderSize)
		for j := range rs[i].header {
			rs[i].header[j] = b[j*nr+i]
		}
	}
	b = b[nr*journalHeaderSize:]
	for i := range rs {
		rs[i].crc = b[i*4 : i*4+4]
	}
	b = b[nr*4:]
	remaining := len(b)
	for i := range rs {
		n := int(binary.BigEndian.Uint32(rs[i].header[16:20]))
		if n > remaining {
			return nil, io.ErrUnexpectedEOF
		}
		remaining -= n
		rs[i].payload = make([]byte, n)
	}
	if remaining != 0 {
		return nil, fmt.Errorf("payload length")
	}
	if mode == "headers" {
		for i := range rs {
			n := len(rs[i].payload)
			copy(rs[i].payload, b[:n])
			b = b[n:]
		}
	} else {
		g, ks := seal201Groups(rs)
		for _, k := range ks {
			rows := g[k]
			if len(rows) >= 8 && k.n <= 1024 {
				for c := 0; c < k.n; c++ {
					for _, i := range rows {
						rs[i].payload[c] = b[0]
						b = b[1:]
					}
				}
			} else {
				for _, i := range rows {
					copy(rs[i].payload, b[:k.n])
					b = b[k.n:]
				}
			}
		}
	}
	var out []byte
	for _, r := range rs {
		out = append(out, r.header...)
		out = append(out, r.payload...)
		out = append(out, r.crc...)
	}
	return out, nil
}
func TestBacklogSeal201Transform(t *testing.T) {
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
			j := 0
			var blockN int
			for i, r := range rows {
				n := len(r.header) + len(r.payload) + len(r.crc)
				if blockN > 0 && blockN+n > sealBlockTarget {
					blocks = append(blocks, rows[j:i])
					j = i
					blockN = 0
				}
				blockN += n
			}
			if j < len(rows) {
				blocks = append(blocks, rows[j:])
			}
			for _, variant := range []string{"plain", "headers", "typed-columns"} {
				for _, level := range []int{1, 6, 9} {
					var encoded int
					var enc, dec time.Duration
					for _, block := range blocks {
						var orig []byte
						for _, r := range block {
							orig = append(orig, r.header...)
							orig = append(orig, r.payload...)
							orig = append(orig, r.crc...)
						}
						at := time.Now()
						src := orig
						if variant != "plain" {
							src = seal201Transform(block, variant)
						}
						var compressed bytes.Buffer
						w, e := flate.NewWriter(&compressed, level)
						if e != nil {
							t.Fatal(e)
						}
						if _, e = w.Write(src); e != nil {
							t.Fatal(e)
						}
						if e = w.Close(); e != nil {
							t.Fatal(e)
						}
						enc += time.Since(at)
						encoded += compressed.Len()
						at = time.Now()
						rd := flate.NewReader(bytes.NewReader(compressed.Bytes()))
						got, e := io.ReadAll(rd)
						rd.Close()
						if e != nil {
							t.Fatal(e)
						}
						if variant != "plain" {
							got, e = seal201Inverse(got, variant)
							if e != nil {
								t.Fatal(e)
							}
						}
						dec += time.Since(at)
						if !bytes.Equal(orig, got) {
							t.Fatal("journal bytes changed")
						}
					}
					t.Logf("mode=%s variant=%s level=%d raw=%d blocks=%d encoded=%d enc=%s dec=%s", mode, variant, level, len(raw), len(blocks), encoded, enc, dec)
				}
			}
			proof, e := s.Verify(true)
			if e != nil || !proof.OK() {
				t.Fatal(e, proof.Issues)
			}
		})
	}
}
