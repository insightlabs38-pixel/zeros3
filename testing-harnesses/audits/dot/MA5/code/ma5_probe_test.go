//go:build linux

package main

import (
	"bytes"
	"compress/flate"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func ma5SpanFixture(tb testing.TB, native bool, rawFirst bool) (*packState, [32]byte, packLoc, []byte) {
	tb.Helper()
	root := tb.TempDir()
	for _, p := range []string{tierTmpDir(root, tierHot), tierPackDir(root, tierHot)} {
		if err := os.MkdirAll(p, 0755); err != nil {
			tb.Fatal(err)
		}
	}
	src, err := os.ReadFile("zeros3.go")
	if err != nil {
		tb.Fatal(err)
	}
	src = src[70000 : 70000+65536]
	if rawFirst {
		// A control for the combination of raw and compressed blocks.
		for i := range 4096 {
			src[i] = byte(df18Digest(i)[0])
		}
	}
	sum := sha256.Sum256(src)
	c := newBlockCompressor(true, 12)
	var stored []byte
	var ok bool
	codec := byte(packCodecBlocked)
	if native {
		stored, ok = c.encodeNative(src)
		codec = packCodecNative
	} else {
		stored, ok = c.encodeBlocked(src)
	}
	if !ok {
		tb.Fatalf("encoder declined codec=%d on fixture", codec)
	}
	b, err := (&Store{root: root}).newPackBuilder(tierHot, nil, 1)
	if err != nil {
		tb.Fatal(err)
	}
	b.addEncoded(sum, len(src), stored, codec)
	path, _, err := b.Finish()
	if err != nil {
		tb.Fatal(err)
	}
	if err := os.Rename(path, filepath.Join(tierPackDir(root, tierHot), hex.EncodeToString(b.sum[:])+packFileSuffix)); err != nil {
		tb.Fatal(err)
	}
	st, err := loadPackState(root, 1)
	if err != nil {
		tb.Fatal(err)
	}
	loc, ok := st.lookup(sum)
	if !ok || loc.codec != codec {
		tb.Fatalf("wrong locator %+v", loc)
	}
	return st, sum, loc, src
}

func TestMA5SpanExact(t *testing.T) {
	for _, native := range []bool{false, true} {
		for _, rawFirst := range []bool{false, true} {
			st, sum, loc, src := ma5SpanFixture(t, native, rawFirst)
			w := &packWindows{}
			for _, win := range []*packWindows{nil, w} {
				for _, q := range [][2]int64{{0, 31}, {4095, 12}, {123, 16384}, {30000, 35789}, {int64(len(src)) - 5, 5}} {
					p, at, err := st.readPackedSpan(sum, loc, q[0], q[1], nil, win)
					if err != nil || at > q[0] || at+int64(len(p)) < min(int64(len(src)), q[0]+q[1]) || !bytes.Equal(src[at:at+int64(len(p))], p) {
						t.Fatalf("span %+v at %d: %v", q, at, err)
					}
				}
			}
		}
	}
}

func BenchmarkMA5Span(b *testing.B) {
	for _, native := range []bool{false, true} {
		st, sum, loc, _ := ma5SpanFixture(b, native, false)
		for _, n := range []int64{4096, 32768} {
			for _, cached := range []bool{false, true} {
				b.Run(fmt.Sprintf("native-%t/%d/cached-%t", native, n, cached), func(b *testing.B) {
					var w *packWindows
					if cached {
						w = &packWindows{}
					}
					_, _, err := st.readPackedSpan(sum, loc, 8192, n, nil, w)
					if err != nil {
						b.Fatal(err)
					}
					b.ReportAllocs()
					b.ResetTimer()
					for range b.N {
						p, _, err := st.readPackedSpan(sum, loc, 8192, n, nil, w)
						if err != nil || int64(len(p)) != n {
							b.Fatal(err, len(p))
						}
					}
				})
			}
		}
	}
}

func TestMA5RepeatCopies(t *testing.T) {
	dict := make([]byte, 32768)
	for i := range dict {
		dict[i] = byte(i/9) ^ byte(i)
	}
	for _, op := range []int{0, 1, 7, 16, 26, 120, 256, 384} {
		for _, dist := range []int{1, 2, 3, 4, 5, 7, 8, 13, 16, 29, 64, 127, 256, 1024, 32768} {
			for _, length := range []int{3, 7, 18, 31, 32, 33, 63, 64, 65, 127, 128, 129, 257, 258} {
				want, got := make([]byte, op+length+16), make([]byte, op+length+16)
				for i := 0; i < op; i++ {
					want[i] = byte(i/5) ^ byte(i)
					got[i] = want[i]
				}
				for j := range length {
					s := op + j - dist
					if s < 0 {
						want[op+j] = dict[len(dict)+s]
					} else {
						want[op+j] = want[s]
					}
				}
				if !infCopy(got, dict, op, dist, length) || !bytes.Equal(want, got) {
					t.Fatalf("copy position=%d distance=%d length=%d", op, dist, length)
				}
			}
		}
	}
}

func BenchmarkMA5Inflate(b *testing.B) {
	src, err := os.ReadFile("zeros3.go")
	if err != nil {
		b.Fatal(err)
	}
	for _, tc := range []struct {
		name string
		data []byte
	}{
		{"period-1", bytes.Repeat([]byte("q"), 65536)},
		{"period-3", bytes.Repeat([]byte("abc"), 21845)},
		{"period-7", bytes.Repeat([]byte("abcdefg"), 9362)},
		{"source", src[70000 : 70000+65536]},
	} {
		b.Run(tc.name, func(b *testing.B) {
			var enc bytes.Buffer
			w, err := flate.NewWriter(&enc, flate.BestSpeed)
			if err != nil {
				b.Fatal(err)
			}
			if _, err := w.Write(tc.data); err != nil {
				b.Fatal(err)
			}
			if err := w.Close(); err != nil {
				b.Fatal(err)
			}
			out := make([]byte, len(tc.data))
			if err := inflateExact(out, enc.Bytes(), nil); err != nil || !bytes.Equal(out, tc.data) {
				b.Fatal(err)
			}
			b.ReportAllocs()
			b.SetBytes(int64(len(out)))
			b.ResetTimer()
			for range b.N {
				if err := inflateExact(out, enc.Bytes(), nil); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
