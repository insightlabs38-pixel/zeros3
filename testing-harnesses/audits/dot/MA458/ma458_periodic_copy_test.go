package main

import (
	"bytes"
	"fmt"
	"testing"
)

func TestMA458Periodic(t *testing.T) {
	for _, offset := range []int{1, 2, 3, 7, 8, 15, 31, 63, 64, 127, 512, 4096, 1 << 16} {
		seed := make([]byte, offset)
		for i := range seed {
			seed[i] = byte(i*17 + i/251)
		}
		for _, n := range []int{3, 7, max(3, offset-1), offset + 1, 2*offset - 1, 4093, 65531, repZSmaxBlock} {
			if n < 3 {
				continue
			}
			h := repZShistory{buf: append([]byte(nil), seed...), window: int64(offset)}
			r := [3]uint32{1, 4, 8}
			row := []repZSseqRec{{ll: 0, of: uint32(offset + 3), ml: uint32(n)}}
			if e := h.exec(row, nil, &r, repZSmaxBlock); e != nil {
				t.Fatal(e)
			}
			want := bytes.Repeat(seed, 1+(n+offset-1)/offset)[:offset+n]
			if !bytes.Equal(h.buf, want) || r[0] != uint32(offset) {
				t.Fatalf("offset %d length %d", offset, n)
			}
		}
	}
	ma455Each(func(f string, k int) {
		t.Run(fmt.Sprintf("%s/%d", f, k), func(t *testing.T) {
			p, _, _ := ma455Corpus(t, f, k)
			pos := 4 + repZSfhdLen(p[4])
			h, e := repZSparseFrameHeader(p[4:pos], (repZSLimits{}).fill())
			if e != nil {
				t.Fatal(e)
			}
			var st repZScodingState
			off := [3]uint32{1, 4, 8}
			var seqs, overlap, stock, new, bytesCopied int64
			for {
				v := int(p[pos]) | int(p[pos+1])<<8 | int(p[pos+2])<<16
				pos += 3
				typ, size := repZSBlockType((v>>1)&3), v>>3
				if typ == repZSBlockRLE {
					size = 1
				}
				if typ == repZSBlockCompressed {
					b, e := repZSscanBlock(&st, p[pos:pos+size], h.blockMax())
					if e != nil {
						t.Fatal(e)
					}
					if b.seq.n > 0 {
						tr, _, e := repZSdecodeSeqs(&b.seq)
						if e != nil {
							t.Fatal(e)
						}
						for _, s := range tr {
							d, e := repZSresolveOffset(&off, s)
							if e != nil || d == 0 {
								t.Fatalf("offset: %d %v", d, e)
							}
							seqs++
							n, k := int64(s.ml), int64(d)
							bytesCopied += n
							stock += (n + k - 1) / k
							if n > k {
								overlap++
							}
							for n > 0 {
								m := min(n, k)
								k += m
								n -= m
								new++
							}
						}
					}
				}
				pos += size
				if v&1 != 0 {
					break
				}
			}
			t.Logf("sequences=%d overlapping=%d copied_B=%d stock_iterations=%d doubling_iterations=%d", seqs, overlap, bytesCopied, stock, new)
		})
	})
}

func BenchmarkMA458Periodic(b *testing.B) {
	for _, off := range []int{1, 3, 8, 64, 4096, 16384} {
		for _, n := range []int{31, 4096, 65536} {
			b.Run(fmt.Sprintf("offset-%d/length-%d", off, n), func(b *testing.B) {
				h := repZShistory{buf: make([]byte, off, off+n), window: 131072}
				r := [3]uint32{1, 4, 8}
				row := []repZSseqRec{{of: uint32(off + 3), ml: uint32(n)}}
				b.SetBytes(int64(n))
				for b.Loop() {
					h.buf = h.buf[:off]
					if e := h.exec(row, nil, &r, repZSmaxBlock); e != nil {
						b.Fatal(e)
					}
				}
			})
		}
	}
}
