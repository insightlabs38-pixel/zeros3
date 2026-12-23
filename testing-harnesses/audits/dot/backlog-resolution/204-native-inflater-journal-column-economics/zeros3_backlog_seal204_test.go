package main

import (
	"bytes"
	"compress/flate"
	"fmt"
	"hash/crc32"
	"io"
	"runtime"
	"testing"
	"time"
)

func TestBacklogSeal204NativeInflate(t *testing.T) {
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
			type block struct {
				raw, plain, coded []byte
				codedLen          int
			}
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
				data = append(data, block{orig, compress(orig), compress(seal201Transform(rs, "typed-columns")), len(seal201Transform(rs, "typed-columns"))})
			}
			for rep := 0; rep < 6; rep++ {
				variants := []string{"native-plain", "native-columns", "native-columns-reuse"}
				for i := range variants {
					variant := variants[(rep+i)%len(variants)]
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					start := time.Now()
					var scratch []byte
					for range 12 {
						for _, d := range data {
							crc := crc32.Checksum(d.raw, castagnoliTable)
							var got []byte
							var e error
							if variant == "native-plain" {
								got, e = inflateSealBlock(d.plain, sealIndexEntry{logLen: int64(len(d.raw)), crc: crc}, "local-reference")
							} else {
								var buf []byte
								if variant == "native-columns-reuse" {
									if cap(scratch) < d.codedLen {
										scratch = make([]byte, d.codedLen)
									}
									buf = scratch[:d.codedLen]
								} else {
									buf = make([]byte, d.codedLen)
								}
								var coded []byte
								coded, e = inflateInto(buf, d.coded, nil, d.codedLen)
								if e == nil && len(coded) != d.codedLen {
									e = io.ErrUnexpectedEOF
								}
								if e == nil {
									got, e = seal203Inverse(coded, "typed-columns")
								}
								if e == nil && crc32.Checksum(got, castagnoliTable) != crc {
									e = fmt.Errorf("CRC mismatch")
								}
							}
							if e != nil || !bytes.Equal(got, d.raw) {
								t.Fatal("exact native bytes", e)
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
