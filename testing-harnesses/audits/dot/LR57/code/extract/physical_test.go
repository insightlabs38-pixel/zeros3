package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/rand"
	"os"
	"path/filepath"
	"testing"
)

var ma92files = []string{"bss-1.0-NONE.parquet", "bss-2.0-SNAPPY.parquet", "bss-2.0-LZ4.parquet", "dict-1.0-NONE.parquet", "dict-2.0-SNAPPY.parquet", "plain-2.0-LZ4.parquet", "rle-2.0-SNAPPY.parquet"}
var ma92sink int

func ma92input(t testing.TB, n string) []byte {
	t.Helper()
	p, e := os.ReadFile(filepath.Join(os.Getenv("MA92_ASSETS"), n))
	if e != nil {
		t.Fatal(e)
	}
	return p
}

type ma92Page struct {
	key        string
	p          repPQPage
	s          repPQcolSpec
	d          *repPQdict
	level, val []byte
}

func ma92Pages(t testing.TB, name string) []ma92Page {
	t.Helper()
	x := ma92input(t, name)
	r := bytes.NewReader(x)
	lim := repPQLimits{Hard: true}.norm()
	f, e := repPQOpen(r, int64(len(x)), lim)
	if e != nil {
		t.Fatal(e)
	}
	a := repPQNewAnalyzer(r, f, lim)
	var out []ma92Page
	for _, rg := range f.RowGroups {
		for _, cc := range rg.Chunks {
			c := cc
			sp := a.spec(c.Col)
			var d *repPQdict
			e := f.Pages(r, &c, func(p *repPQPage, _ []byte) error {
				l, v, _, e := a.readPage(&c, p, sp)
				if e != nil {
					return e
				}
				if p.Type == repPQPageDict {
					rec, k, e := repPQdecodePlain(sp, v, int(p.NumValues), lim)
					if e != nil || k != len(v) {
						return fmt.Errorf("dict %d/%d %v", k, len(v), e)
					}
					d = repPQnewDict(rec)
					return nil
				}
				if p.Type == repPQPageData || p.Type == repPQPageDataV2 {
					out = append(out, ma92Page{f.Columns[c.Col].Name, *p, sp, d, l, v})
				}
				return nil
			})
			if e != nil {
				t.Fatal(name, c.Col, e)
			}
		}
	}
	return out
}
func TestMA92Physical(t *testing.T) {
	lim := repPQLimits{Hard: true}.norm()
	for _, n := range ma92files {
		exact := 0
		opaque := 0
		h := sha256.New()
		kinds := map[int32]int{}
		for _, x := range ma92Pages(t, n) {
			if !repPQencodingSupported(x.s, x.p.Enc) {
				opaque++
				_, _, e := repPQdecodePage(&x.p, x.s, x.d, x.level, x.val, lim)
				if !errors.Is(e, repPQErrUnsupported) {
					t.Fatalf("%s:%s unsupported mismatch %v", n, x.key, e)
				}
				continue
			}
			p, l, e := repPQdecodePage(&x.p, x.s, x.d, x.level, x.val, lim)
			if e != nil {
				t.Fatal(n, x.key, e)
			}
			l.LvlExpl = x.s.MaxDef > 0
			l.ValExpl = repPQdictEnc(x.p.Enc) || x.p.Enc == repPQEncRLE
			a, ok := repPQencodeLevels(&x.p, x.s, p.defs, l)
			b, ok2 := repPQencodeValues(&x.p, x.s, x.d, &p, l)
			if !ok || !ok2 || !bytes.Equal(a, x.level) || !bytes.Equal(b, x.val) {
				t.Fatalf("layout %s %s %d levels %v values %v", n, x.key, x.p.Enc, bytes.Equal(a, x.level), bytes.Equal(b, x.val))
			}
			fmt.Fprintf(h, "%s/%d/%d/%x/%x/%x;", x.key, x.p.Off, x.p.Enc, sha256.Sum256(p.vals.buf), sha256.Sum256(a), sha256.Sum256(b))
			exact++
			kinds[x.p.Enc]++
		}
		t.Logf("physical %s exact=%d unsupported=%d encodings=%v fingerprint=%x", n, exact, opaque, kinds, h.Sum(nil))
		if exact == 0 || (n == "rle-2.0-SNAPPY.parquet" && opaque == 0) {
			t.Fatal("coverage", n)
		}
	}
}
func TestMA92Bool(t *testing.T) {
	sp := repPQcolSpec{Phys: repPQTBoolean}
	lim := (repPQLimits{}).norm()
	for v := 0; v < 256; v++ {
		for n := 0; n <= 17; n++ {
			src := bytes.Repeat([]byte{byte(v)}, (n+7)/8)
			r, k, e := repPQdecodePlain(sp, src, n, lim)
			if e != nil || k != len(src) {
				t.Fatal(n, v, k, e)
			}
			for i, x := range r.buf {
				if x != byte(v)>>uint(i%8)&1 {
					t.Fatal(v, n, i, x)
				}
			}
			// Re-encode the original bool truth pattern with non-canonical nonzero values too.
			for i := range r.buf {
				if r.buf[i] != 0 {
					r.buf[i] = byte((i*17+61)%255 + 1)
				}
			}
			z := repPQencodePlain(sp, &r)
			if n%8 != 0 {
				src[len(src)-1] &= byte(1<<uint(n%8) - 1)
			}
			if !bytes.Equal(src, z) {
				t.Fatal(v, n, src, z)
			}
		}
	}
}
func TestMA92Splits(t *testing.T) {
	rng := rand.New(rand.NewSource(92))
	lim := (repPQLimits{}).norm()
	for _, w := range []int{1, 2, 3, 4, 5, 7, 8, 12, 16, 31, 33, 127} {
		for _, n := range []int{0, 1, 2, 4, 7, 8, 9, 63, 64, 65, 255, 257, 4097} {
			src := make([]byte, n*w)
			rng.Read(src)
			s := repPQcolSpec{Phys: repPQTFixedLen, TypeLen: w}
			p := repPQPage{Enc: repPQEncByteStrSplt, NumValues: int32(n)}
			v := repPQpageContent{vals: repPQrecs{fixed: w, buf: src, n: n}}
			b, ok := repPQencodeValues(&p, s, nil, &v, repPQlayout{})
			if !ok {
				t.Fatal(w, n)
			}
			for i, u := range src {
				if b[(i%w)*n+i/w] != u {
					t.Fatal("distribution", w, n, i)
				}
			}
			a, _, e := repPQdecodePage(&p, s, nil, nil, b, lim)
			if e != nil || !bytes.Equal(a.vals.buf, src) {
				t.Fatal(w, n, e)
			}
		}
	}
}
func TestMA92DictionaryLimit(t *testing.T) {
	lim := (repPQLimits{MaxPage: 8}).norm()
	s := repPQcolSpec{Phys: repPQTInt32}
	p := repPQPage{Enc: repPQEncRLEDict, NumValues: 2}
	r := repPQrecs{fixed: 4, buf: make([]byte, 8), n: 2}
	d := repPQnewDict(r)
	val := append([]byte{1}, repPQhybridEncodeStd([]uint32{0, 1}, 1)...)
	a, _, e := repPQdecodePage(&p, s, d, nil, val, lim)
	if e != nil || len(a.vals.buf) != 8 {
		t.Fatal(e)
	}
	lim.MaxPage = 7
	if _, _, e := repPQdecodePage(&p, s, d, nil, val, lim); !errors.Is(e, repPQErrLimit) {
		t.Fatal(e)
	}
}
func ma92encode(t testing.TB, data []byte, o repPQOptions) ([]byte, repPQSizes, repPQStats, map[repPQID][]byte, []byte) {
	t.Helper()
	seen := map[repPQID][]byte{}
	order := sha256.New()
	w, s, st, e := repPQEncode(bytes.NewReader(data), int64(len(data)), o, func(k string, id repPQID, b []byte) error {
		if id != sha256.Sum256(b) {
			return errors.New("member identity")
		}
		if old, ok := seen[id]; ok && !bytes.Equal(b, old) {
			return errors.New("same identity different bytes")
		}
		if _, ok := seen[id]; !ok {
			seen[id] = bytes.Clone(b)
		}
		fmt.Fprintf(order, "%d/%s/%x/%d;", len(k), k, id, len(b))
		return nil
	})
	if e != nil {
		t.Fatal(e)
	}
	return w, s, st, seen, order.Sum(nil)
}
func TestMA92Native(t *testing.T) {
	lim := (repPQLimits{Hard: true}).norm()
	for _, f := range ma92files {
		src := ma92input(t, f)
		for _, v := range []struct {
			cut    repPQCutMode
			forced bool
		}{{repPQCutContent, false}, {repPQCutFixed, true}, {repPQCutPage, false}, {repPQCutRecord, false}} {
			o := repPQOptions{Cut: v.cut, FixedCount: 257, NoPredict: v.forced, ColumnClasses: true, Limits: lim}
			w, sz, st, seen, order := ma92encode(t, src, o)
			get := func(k repPQID) ([]byte, error) {
				a, ok := seen[k]
				if !ok {
					return nil, io.ErrUnexpectedEOF
				}
				return a, nil
			}
			var b bytes.Buffer
			if e := repPQDecode(&b, w, get, lim); e != nil || !bytes.Equal(b.Bytes(), src) {
				t.Fatal(f, v, e)
			}
			if f == "rle-2.0-SNAPPY.parquet" && st.OpaqueChunks == 0 {
				t.Fatal("fallback vanished", f, v)
			}
			for _, from := range []int{0, 4, len(src)/2 - 13, len(src)*3/4 + 5, len(src) - 1024, len(src)} {
				b.Reset()
				n := min(4096, len(src)-from)
				_, e := repPQDecodeRange(&b, w, get, int64(from), int64(n), lim)
				if e != nil || !bytes.Equal(b.Bytes(), src[from:from+n]) {
					t.Fatal(f, v, from, e)
				}
			}
			stable, _ := json.Marshal([]any{sz, st})
			t.Logf("native %s %d %v wire=%x count=%x order=%x logical=%d opaque=%d", f, v.cut, v.forced, sha256.Sum256(w), sha256.Sum256(stable), order, st.LogicalChunks, st.OpaqueChunks)
		}
	}
}
func BenchmarkMA92Page(b *testing.B) {
	lim := repPQLimits{Hard: true}.norm()
	for _, f := range []string{ma92files[0], ma92files[4], ma92files[5]} {
		seen := map[string]bool{}
		for _, x := range ma92Pages(b, f) {
			key := fmt.Sprintf("%s/%s/%d", f, x.key, x.p.Enc)
			if seen[key] {
				continue
			}
			seen[key] = true
			decoded, l, e := repPQdecodePage(&x.p, x.s, x.d, x.level, x.val, lim)
			if e != nil {
				b.Fatal(e)
			}
			b.Run(key+"/decode", func(b *testing.B) {
				b.ReportAllocs()
				b.SetBytes(int64(len(x.val) + len(x.level)))
				for b.Loop() {
					v, _, e := repPQdecodePage(&x.p, x.s, x.d, x.level, x.val, lim)
					if e != nil {
						b.Fatal(e)
					}
					ma92sink += v.vals.n
				}
			})
			b.Run(key+"/encode", func(b *testing.B) {
				b.ReportAllocs()
				b.SetBytes(int64(len(x.val) + len(x.level)))
				for b.Loop() {
					p, ok := repPQencodeValues(&x.p, x.s, x.d, &decoded, l)
					if !ok {
						b.Fatal("values")
					}
					q, ok := repPQencodeLevels(&x.p, x.s, decoded.defs, l)
					if !ok {
						b.Fatal("levels")
					}
					ma92sink += len(p) + len(q)
				}
			})
		}
	}
}
func BenchmarkMA92Round(b *testing.B) {
	for _, f := range []string{ma92files[0], ma92files[1], ma92files[4], ma92files[5]} {
		p := ma92input(b, f)
		o := repPQOptions{Limits: repPQLimits{Hard: true}, ColumnClasses: true}
		b.Run(f, func(b *testing.B) {
			b.ReportAllocs()
			b.SetBytes(int64(len(p)))
			for b.Loop() {
				w, _, _, e := repPQEncode(bytes.NewReader(p), int64(len(p)), o, func(string, repPQID, []byte) error { return nil })
				if e != nil {
					b.Fatal(e)
				}
				ma92sink += len(w)
			}
		})
	}
}
func FuzzMA92Split(f *testing.F) {
	f.Add([]byte{4, 0, 1, 2, 3, 4, 5, 6, 7})
	f.Add([]byte{8, 0, 1, 2, 3, 4, 5, 6, 7})
	f.Add([]byte{31, 99})
	f.Fuzz(func(t *testing.T, b []byte) {
		if len(b) < 2 || len(b) > 32769 {
			return
		}
		w := int(b[0])%32 + 1
		src := b[1 : 1+((len(b)-1)/w)*w]
		n := len(src) / w
		s := repPQcolSpec{Phys: repPQTFixedLen, TypeLen: w}
		p := repPQPage{Enc: repPQEncByteStrSplt, NumValues: int32(n)}
		v := repPQpageContent{vals: repPQrecs{fixed: w, buf: src, n: n}}
		zipped, ok := repPQencodeValues(&p, s, nil, &v, repPQlayout{})
		if !ok {
			t.Fatal(w, n)
		}
		for i, x := range src {
			if zipped[(i%w)*n+i/w] != x {
				t.Fatal(w, n, i)
			}
		}
		a, _, e := repPQdecodePage(&p, s, nil, nil, zipped, (repPQLimits{}).norm())
		if e != nil || !bytes.Equal(a.vals.buf, src) {
			t.Fatal(w, n, e)
		}
	})
}
