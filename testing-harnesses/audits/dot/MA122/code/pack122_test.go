package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

type rec122 struct {
	name string
	b    []byte
}

func fake122(n, pattern, phase int) []byte {
	b := make([]byte, n)
	r := rand.New(rand.NewSource(int64(n*101 + pattern*652 + phase)))
	r.Read(b)
	if pattern == 0 {
		return b
	}
	phrase := []byte("the writer leases a staging record and charges bytes only after selecting a codec\n")
	for i := range b {
		replace := false
		switch pattern {
		case 1:
			replace = true
		case 2:
			replace = i%8192 >= 4096
		case 3:
			replace = i < 128 || i >= n*7/8
		case 4:
			replace = i < n/8
		case 5:
			replace = i%4096 < 3996
		case 6:
			replace = i/4096%3 != 1
		}
		if replace {
			b[i] = phrase[(i+phase)%len(phrase)]
		}
	}
	return b
}
func items122(t testing.TB, large bool) []rec122 {
	t.Helper()
	var out []rec122
	sizes := []int{1, 4, 32, 127, 4095, 4096, 4097, 8192, 12289, 32768, 65537}
	if large {
		sizes = append(sizes, 131073, 262144, 1048576, 2097152)
	}
	for _, n := range sizes {
		for p := 0; p <= 6; p++ {
			out = append(out, rec122{fmt.Sprintf("mix%d-%d", p, n), fake122(n, p, 0)})
		}
	}
	for _, pat := range strings.Split(os.Getenv("MA122_INPUTS"), ":") {
		if len(pat) == 0 {
			continue
		}
		fs, e := filepath.Glob(pat)
		if e != nil || len(fs) == 0 {
			t.Fatal(pat, e)
		}
		for _, f := range fs {
			b, e := os.ReadFile(f)
			if e != nil {
				t.Fatal(e)
			}
			for p, window := range []int{8192, 65537, 131072, 2097152} {
				if window > len(b) || !large && window > 131072 {
					continue
				}
				at := (len(b) - window) * p / 4
				out = append(out, rec122{fmt.Sprintf("%s-%d", filepath.Base(f), window), b[at : at+window]})
			}
		}
	}
	return out
}
func context122() *packDict {
	d := fake122(8192, 1, 8)
	return &packDict{sha: sha256.Sum256(d), data: d}
}
func equal122(t testing.TB, k byte, p []byte, u []byte, d *packDict, what string) bool {
	t.Helper()
	var fn packDictFunc
	if d != nil {
		fn = func(h [32]byte) (packDictValue, error) {
			if h != ([32]byte{}) && h != d.sha {
				return packDictValue{}, fmt.Errorf("fixture context")
			}
			return packDictValue{data: d.data}, nil
		}
	}
	b, e := decodePackPayloadD(k, p, uint32(len(u)), sha256.Sum256(u), nil, fn, true)
	return e == nil && bytes.Equal(b, u)
}
func TestMA122Records(t *testing.T) {
	rows := items122(t, true)
	var n, weighted, raw, blocked, native, repaired int
	for _, lg := range []uint8{12, 15, 17} {
		for _, context := range []bool{false, true} {
			a, b := newPackCompressorStock122(), newPackCompressor()
			var d *packDict
			if context {
				d = context122()
			}
			for i, row := range rows {
				x := row.b
				for _, mode := range []int{1, 0, 2} {
					if len(x) > maxPackedChunkBytes {
						continue
					}
					for _, v := range []bool{false, true} {
						log := lg
						if mode == 0 {
							log = 0
						}
						a.blockLog, b.blockLog = log, log
						a.native, b.native = mode == 2, mode == 2
						a.blk, b.blk = d, d
						a.preset, b.preset = mode == 0 && v && context, mode == 0 && v && context
						old, c0 := a.encode(x)
						y, c1 := b.encode(x)
						ok := equal122(t, c1, y, x, d, row.name)
						if !ok {
							t.Fatalf("current valid record does not restore: %s mode=%d profile=%d codec=%d", row.name, mode, lg, c1)
						}
						digest := sha256.Sum256(y)
						if c0 != c1 || !bytes.Equal(old, y) {
							if equal122(t, c0, old, x, d, row.name) {
								t.Fatalf("wire changed without a stock byte failure: %s mode=%d profile=%d %d/%d vs %d/%d", row.name, mode, lg, c0, len(old), c1, len(y))
							}
							repaired++
						}
						if c1 == packCodecRaw {
							raw++
						}
						if c1 == packCodecBlocked {
							blocked++
						}
						if c1 == packCodecNative {
							native++
						}
						n++
						weighted += len(x)
						if i%23 == 0 {
							fmt.Printf("PACK122\t%s\t%d\t%d\t%t\t%t\t%d\t%d\t%s\n", row.name, lg, mode, context, v, c1, len(y), hex.EncodeToString(digest[:]))
						}
					}
				}
			}
		}
	}
	t.Logf("exact cases=%d input-bytes=%d blocked=%d native=%d raw=%d repaired=%d", n, weighted, blocked, native, raw, repaired)
}
func TestMA122ResidentCap(t *testing.T) {
	for _, p := range []int{0, 1, 2, 3, 4, 5, 6} {
		for _, n := range []int{64 << 10, 1 << 20, 4 << 20} {
			x := fake122(n, p, 0)
			c := newPackCompressor()
			c.blockLog = 15
			old := newPackCompressorStock122()
			old.blockLog = c.blockLog
			a, ok0 := old.encodeBlocked(x)
			b, ok1 := c.encodeBlocked(x)
			if ok0 != ok1 || !bytes.Equal(a, b) {
				t.Fatal(p, n, ok0, ok1)
			}
			fmt.Printf("CAP122\t%d\t%d\t%t\t%d\t%d\t%d\t%d\n", p, n, ok1, len(b), cap(old.bbuf), cap(c.bbuf), cap(c.out.b))
		}
	}
}
func TestMA122Physical(t *testing.T) {
	d := t.TempDir()
	items := items122(t, false)
	items = slices.DeleteFunc(items, func(x rec122) bool { return len(x.b) < 4095 })
	u := map[[32]byte][]byte{}
	for _, r := range items {
		u[sha256.Sum256(r.b)] = r.b
	}
	for _, mode := range []int{0, 1, 2} {
		a, b := newPackCompressorStock122(), newPackCompressor()
		if mode > 0 {
			a.blockLog, b.blockLog = 12, 12
		}
		a.native, b.native = mode == 2, mode == 2
		makePack := func(stock bool) ([32]byte, int64) {
			t.Helper()
			f, e := os.CreateTemp(d, "scan-*.pack")
			if e != nil {
				t.Fatal(e)
			}
			p := &packBuilder{f: f, path: f.Name(), w: newPackWriter(f), off: packHeaderSize}
			var h [packHeaderSize]byte
			putPackHeader(h[:])
			p.w.Write(h[:])
			seen := map[[32]byte]bool{}
			for _, r := range items {
				sum := sha256.Sum256(r.b)
				if seen[sum] {
					continue
				}
				seen[sum] = true
				var want []byte
				var k byte
				if stock {
					want, k = a.encode(r.b)
				} else {
					want, k = b.encode(r.b)
				}
				if !equal122(t, k, want, r.b, nil, r.name) {
					t.Fatal("physical restore failure", mode, stock, r.name)
				}
				p.addEncoded(sum, len(r.b), want, k)
			}
			path, metadata, e := p.Finish()
			if e != nil {
				t.Fatal(e)
			}
			b0, e := os.ReadFile(path)
			if e != nil {
				t.Fatal(e)
			}
			g, _, e := readPackLayout(bytes.NewReader(b0), int64(len(b0)))
			if e != nil || !slices.Equal(metadata, g) {
				t.Fatal("stored layout", e)
			}
			for _, q := range g {
				if want := u[q.sha]; len(want) == 0 || !equal122(t, q.codec, b0[q.off:q.off+uint64(q.stored)], want, nil, "whole pack") {
					t.Fatal("stored record", q.codec)
				}
			}
			fmt.Printf("ARCH122\t%d\t%t\t%d\t%d\t%x\n", mode, stock, len(g), len(b0), sha256.Sum256(b0))
			return sha256.Sum256(b0), int64(len(b0))
		}
		x, n := makePack(true)
		y, m := makePack(false)
		if n != m || x != y {
			t.Fatal("physical pack bytes changed", mode, n, m)
		}
	}
}

var sink122 []byte

func BenchmarkMA122Stage(b *testing.B) {
	for _, w := range []int{65536, 1 << 20} {
		for _, p := range []int{0, 1, 2, 3, 4} {
			data := fake122(w, p, 0)
			for _, fresh := range []bool{false, true} {
				b.Run(fmt.Sprintf("flate/%d/p%d/fresh-%t", w, p, fresh), func(b *testing.B) {
					c := newPackCompressor()
					c.blockLog = 12
					b.ReportAllocs()
					b.SetBytes(int64(w))
					for b.Loop() {
						if fresh {
							c.bbuf = nil
						}
						sink122, _ = c.encodeBlocked(data)
					}
				})
			}
		}
	}
}
