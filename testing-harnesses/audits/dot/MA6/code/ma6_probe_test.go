//go:build linux

package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

type ma6Input struct {
	name       string
	data, dict []byte
}

func ma6Inputs(tb testing.TB) []ma6Input {
	tb.Helper()
	src, err := os.ReadFile("zeros3.go")
	if err != nil {
		tb.Fatal(err)
	}
	return []ma6Input{
		{"source", src[70000 : 70000+65536], nil},
		{"source-prior-dict", src[70000 : 70000+65536], src[70000-32768 : 70000]},
		{"period-1", bytes.Repeat([]byte("x"), 65536), nil},
		{"period-5", bytes.Repeat([]byte("abcde"), 13107), nil},
	}
}

func TestMA6Receipts(t *testing.T) {
	e := newLZRCEncoder()
	for _, x := range ma6Inputs(t) {
		for _, n := range []int{17, 4095, 4096, 4103, 16384, len(x.data)} {
			data := x.data[:n]
			e.setDict(x.dict, nil)
			encoded, ok := e.encodeBlock(nil, data, len(data)*3+1000)
			if !ok {
				t.Fatal("valid reference stream did not encode")
			}
			out := append(bytes.Clone(x.dict), make([]byte, n)...)
			var m lzrcModel
			m.reset()
			if err := lzrcDecode(out, len(x.dict), encoded, &m); err != nil || !bytes.Equal(out[len(x.dict):], data) {
				t.Fatal(x.name, n, err)
			}
			t.Logf("receipt %s %d %d %x", x.name, n, len(encoded), sha256.Sum256(encoded))
		}
	}
}

func BenchmarkMA6Decode(b *testing.B) {
	e := newLZRCEncoder()
	for _, x := range ma6Inputs(b) {
		e.setDict(x.dict, nil)
		encoded, ok := e.encodeBlock(nil, x.data, len(x.data)*3+1000)
		if !ok {
			b.Fatal("valid reference stream did not encode")
		}
		b.Run(x.name, func(b *testing.B) {
			out := append(bytes.Clone(x.dict), make([]byte, len(x.data))...)
			var m lzrcModel
			b.SetBytes(int64(len(x.data)))
			b.ReportAllocs()
			b.ResetTimer()
			for range b.N {
				m.reset()
				if err := lzrcDecode(out, len(x.dict), encoded, &m); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

func BenchmarkMA6Encode(b *testing.B) {
	for _, x := range ma6Inputs(b) {
		b.Run(x.name, func(b *testing.B) {
			e := newLZRCEncoder()
			e.setDict(x.dict, nil)
			out := make([]byte, 0, len(x.data)*2)
			if _, ok := e.encodeBlock(out, x.data, len(x.data)*3+1000); !ok {
				b.Fatal("warm setup failed")
			}
			b.SetBytes(int64(len(x.data)))
			b.ReportAllocs()
			b.ResetTimer()
			for range b.N {
				if _, ok := e.encodeBlock(out, x.data, len(x.data)*3+1000); !ok {
					b.Fatal("valid stream did not encode")
				}
			}
		})
	}
}

func BenchmarkMA6FD(b *testing.B) {
	p := make([]string, 32)
	root := b.TempDir()
	for i := range p {
		p[i] = filepath.Join(root, fmt.Sprintf("%d.pack", i))
		if err := os.WriteFile(p[i], []byte{byte(i)}, 0600); err != nil {
			b.Fatal(err)
		}
	}
	for _, n := range []int{1, 8, 32} {
		for _, nread := range []bool{false, true} {
			b.Run(fmt.Sprintf("keys-%d/read-%t", n, nread), func(b *testing.B) {
				c := &packFDCache{}
				defer c.close()
				for _, path := range p[:n] {
					d, err := c.get(path)
					if err != nil {
						b.Fatal(err)
					}
					c.put(d)
				}
				start := c.opens.Load()
				b.ReportAllocs()
				b.ResetTimer()
				b.RunParallel(func(pb *testing.PB) {
					var j uint64 = 17
					var buf [1]byte
					for pb.Next() {
						j = j*6364136223846793005 + 1
						k := int(j>>32) & (n - 1)
						d, err := c.get(p[k])
						if err != nil {
							b.Error(err)
							return
						}
						if nread {
							if _, err := d.f.ReadAt(buf[:], 0); err != nil || buf[0] != byte(k) {
								b.Error(err, buf[0], k)
							}
						}
						c.put(d)
					}
				})
				b.StopTimer()
				if start != c.opens.Load() {
					b.Fatal("warmed keys should remain available")
				}
			})
		}
	}
}
