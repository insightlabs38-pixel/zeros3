package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func ma110Paths(t testing.TB) []string {
	t.Helper()
	paths := []string{}
	for _, g := range strings.Split(os.Getenv("MA110_CLR"), ":") {
		x, e := filepath.Glob(g)
		if e != nil {
			t.Fatal(e)
		}
		paths = append(paths, x...)
	}
	if len(paths) == 0 {
		t.Skip("set MA110_CLR")
	}
	return paths
}
func ma110Bodies(t testing.TB, d []byte) []repCLBodyInfo {
	t.Helper()
	r := bytes.NewReader(d)
	f, e := repCLParse(r, int64(len(d)), repCLLimits{})
	if e != nil {
		t.Fatal(e)
	}
	s := &repCLclrSource{r: r, size: f.Size, lo: -1}
	b, e := repCLcompactFindBodiesAt(f, s, true)
	if e != nil {
		t.Fatal(e)
	}
	return b
}
func TestMA110Corpus(t *testing.T) {
	for _, p := range ma110Paths(t) {
		d, e := os.ReadFile(p)
		if e != nil {
			t.Fatal(e)
		}
		receipts := sha256.New()
		n, tokens, clauses, typed, code, fat, dup, maxTok := 0, 0, 0, 0, 0, 0, 0, 0
		var by [12]int
		seen := map[int64]bool{}
		for _, info := range ma110Bodies(t, d) {
			fmt.Fprintf(receipts, "%#v\n", info)
			if info.Opaque {
				continue
			}
			v := info.Body
			if seen[v.Off] {
				dup++
				continue
			}
			seen[v.Off] = true
			x, ok := repCLParseBody(d, v.Off, true)
			if !ok {
				t.Fatal(p, v.Off)
			}
			fmt.Fprintf(receipts, "%#v\n", x)
			n++
			tokens += len(v.Toks)
			clauses += len(v.Clauses)
			code += v.CodeLen
			maxTok = max(maxTok, len(v.Toks))
			by[min(len(v.Toks), len(by)-1)]++
			for _, cl := range v.Clauses {
				if cl.TokOff != 0 {
					typed++
				}
			}
			if v.Fat {
				fat++
			}
		}
		t.Logf("cil110\t%s\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%v\t%x", filepath.Base(p), n, tokens, clauses, typed, code, fat, dup, maxTok, by, receipts.Sum(nil))
	}
}
func TestMA110Synthetic(t *testing.T) {
	h := sha256.New()
	samples := 0
	r := rand.New(rand.NewSource(0x110))
	check := func(span []byte, strict bool) {
		framed := append([]byte{0x5a, 0xb2, 0xaa, byte(len(span)<<2 | 2)}, span...)
		v, ok := repCLParseBody(framed, 3, strict)
		fmt.Fprintf(h, "%t\t%#v\n", ok, v)
		samples++
	}
	for i := range 512 {
		for j := range 13 {
			for k := range 4 {
				b := []byte{byte(i)}
				if i >= 256 {
					b = append([]byte{0xfe}, b...)
				}
				for range j {
					b = append(b, []byte{0x00, 0x01, 0x11, 0x70}[k])
				}
				check(b, true)
				check(b, false)
			}
		}
	}
	for i := range 8192 {
		v := make([]byte, 1+r.Intn(60))
		r.Read(v)
		if i%4 == 0 {
			for j := 0; j < len(v); j += 5 {
				if j+5 <= len(v) {
					v[j] = 0x28
					binary.LittleEndian.PutUint32(v[j+1:], uint32(r.Intn(65535)+1)|0x06000000)
				}
			}
		}
		check(v, true)
		check(v, false)
	}
	t.Logf("controls110\t%d\t%x", samples, h.Sum(nil))
}
func TestMA110EH(t *testing.T) {
	h := sha256.New()
	cases := 0
	for _, large := range []bool{false, true} {
		for _, more := range []bool{false, true} {
			for _, c := range []int{0, 1, 2, 3, 4, 8, 20} {
				for _, typ := range []uint32{0, 1, 2, 4, 16, 0x100} {
					es := 12
					if large {
						es = 24
					}
					n := 4 + es*c
					v := make([]byte, 16+n)
					v[0] = 0x0b
					v[1] = 0x30
					v[4] = 1
					v[12] = 0x2a
					v[16] = 1
					if more {
						v[16] |= 0x80
					}
					if large {
						v[16] |= 0x40
					}
					v[17] = byte(n)
					if large {
						v[18] = byte(n >> 8)
					}
					for i := range c {
						q := v[20+i*es:]
						if large {
							binary.LittleEndian.PutUint32(q, typ)
							binary.LittleEndian.PutUint32(q[20:], 0x02000007)
						}
						if !large {
							binary.LittleEndian.PutUint16(q, uint16(typ))
							binary.LittleEndian.PutUint32(q[8:], 0x02000007)
						}
					}
					if more {
						for len(v)%4 != 0 {
							v = append(v, 0)
						}
						v = append(v, 2, 4, 0, 0)
					}
					for _, s := range []bool{true, false} {
						for _, e := range []int{len(v), len(v) - 1, max(1, len(v)-es)} {
							b, ok := repCLParseBody(v[:e], 0, s)
							fmt.Fprintf(h, "%t\t%#v\n", ok, b)
							cases++
						}
					}
				}
			}
		}
	}
	t.Logf("eh110\t%d\t%x", cases, h.Sum(nil))
}

var ma110Sink repCLBody

func BenchmarkMA110Bodies(b *testing.B) {
	for _, p := range ma110Paths(b) {
		d, e := os.ReadFile(p)
		if e != nil {
			b.Fatal(e)
		}
		var offs []int64
		seen := map[int64]bool{}
		for _, r := range ma110Bodies(b, d) {
			if !r.Opaque && !seen[r.Body.Off] {
				offs = append(offs, r.Body.Off)
				seen[r.Body.Off] = true
			}
		}
		b.Run(filepath.Base(p), func(b *testing.B) {
			b.ReportAllocs()
			for range b.N {
				for _, o := range offs {
					r, ok := repCLParseBody(d, o, true)
					if !ok {
						b.Fatal(o)
					}
					ma110Sink = r
				}
			}
		})
	}
}

func TestMA110TokenClasses(t *testing.T) {
	h := sha256.New()
	n := 0
	for table := range 256 {
		for c := range 256 {
			for _, row := range []uint32{0, 1, 0x100, 0xffffff} {
				result := byte(0)
				if repCLvalidTok(uint32(table)<<24|row, uint8(c)) {
					result = 1
				}
				h.Write([]byte{result})
				n++
			}
		}
	}
	t.Logf("types110\t%d\t%x", n, h.Sum(nil))
}
