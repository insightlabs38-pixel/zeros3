package main

import (
	"bytes"
	"compress/flate"
	"crypto/sha256"
	"fmt"
	"math/rand/v2"
	"testing"
	"time"
)

func alternate289(t *testing.T, data, orig []byte) ([]byte, bool) {
	t.Helper()
	for _, level := range []int{flate.BestSpeed, flate.BestCompression, flate.HuffmanOnly, flate.NoCompression} {
		var b bytes.Buffer
		w, e := flate.NewWriter(&b, level)
		if e != nil {
			t.Fatal(e)
		}
		if _, e = w.Write(data); e != nil {
			t.Fatal(e)
		}
		if e = w.Close(); e != nil {
			t.Fatal(e)
		}
		if !bytes.Equal(b.Bytes(), orig) && b.Len() <= len(data)-max(1, len(data)/16) {
			return b.Bytes(), true
		}
	}
	return nil, false
}

func TestMA289SameCodecNotSameReplacement(t *testing.T) {
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	for family := range 3 {
		want := map[[32]byte][]byte{}
		comp := newPackCompressor()
		writers := make([]*packBuilder, 3)
		for i := range writers {
			w, e := s.newPackBuilder(tierWarm, comp, 160)
			if e != nil {
				t.Fatal(e)
			}
			defer w.Abort()
			writers[i] = w
		}
		rng := rand.New(rand.NewPCG(uint64(83+family), 289))
		for i := range 160 {
			n := 8192 + (i%12)*509
			x := make([]byte, n)
			for j := range x {
				switch family {
				case 0:
					x[j] = byte((j%113 + i*17) ^ (j / 277))
				case 1:
					x[j] = byte("synchronized archive metrics and counts, parent cursors"[j%len("synchronized archive metrics and counts, parent cursors")])
					if rng.IntN(10) == 0 {
						x[j] = byte(rng.Uint32())
					}
				case 2:
					x[j] = byte(rng.IntN(13) + 240)
					if j > 4096 && j%64 < 41 {
						x[j] = x[j-4096]
					}
				}
			}
			copy(x, fmt.Sprintf("fixture %d %d|", family, i))
			sum := sha256.Sum256(x)
			payload, codec := comp.encode(x)
			if codec != packCodecDeflate {
				t.Fatal("not DEFLATE", family, i, codec)
			}
			alt, ok := alternate289(t, x, payload)
			if !ok {
				t.Fatal("no same-codec differing stream", family, i)
			}
			want[sum] = x
			for arm, b := range writers {
				inner := payload
				if arm == 1 || arm == 2 && i == 159 {
					inner = alt
				}
				b.addEncoded(sum, len(x), inner, packCodecDeflate)
			}
		}
		for arm, b := range writers {
			name, entries, e := b.Finish()
			if e != nil || len(entries) != 160 {
				t.Fatal("finish", e, len(entries))
			}
			var checked int
			_, _, e = verifyPackFileWhile(name, func(e packEntry, data, stored []byte) bool {
				checked++
				return e.codec == packCodecDeflate && bytes.Equal(data, want[e.sha])
			})
			if e != nil || checked != 160 {
				t.Fatal("unchanged logical proof", family, arm, e, checked)
			}
			cmp := newPackCompressor()
			for r := range 7 {
				for i := range 3 {
					mode := (r + i) % 3
					visited := 0
					start := time.Now()
					_, _, err := verifyPackFileWhile(name, func(e packEntry, data, stored []byte) bool {
						visited++
						if mode == 1 {
							return true
						}
						encoded, codec := cmp.encode(data)
						return e.codec == codec && bytes.Equal(encoded, stored)
					})
					d := time.Since(start)
					if (err == nil) != (arm == 0 || mode == 1) {
						t.Fatal("physical proof boundaries", family, arm, mode, err)
					}
					if arm == 1 && mode != 1 && visited != 1 || arm == 2 && mode != 1 && visited != 160 {
						t.Fatal("early/late inequality", arm, mode, visited)
					}
					fmt.Printf("MA289 %d %d %d %d %d %d\n", family, arm, r, mode, visited, d.Nanoseconds())
				}
			}
		}
	}
}
