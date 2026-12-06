package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
	"math/rand"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func ma98E(e error) string {
	if e == nil {
		return ""
	}
	return e.Error()
}
func ma98SkipCmp(t testing.TB, data []byte, typ repTCType, lim repTCLimits, offset, depth, used int) (int, int) {
	t.Helper()
	a, b := repTCNewReader(data, lim), ma98RefNew(data, lim)
	a.pos, a.depth, a.values = offset, depth, used
	b.pos, b.depth, b.values = offset, depth, used
	e, f := a.Skip(typ), b.Skip(typ)
	if ma98E(e) != ma98E(f) || a.pos != b.pos || a.depth != b.depth || a.values != b.values {
		t.Fatal("skip state", typ, len(data), lim, offset, depth, used, e, f, a.pos, b.pos, a.depth, b.depth, a.values, b.values)
	}
	return a.pos, a.values
}
func TestMA98Scalars(t *testing.T) {
	r := rand.New(rand.NewSource(98009))
	stable := sha256.New()
	for i := 0; i < 8272; i++ {
		data := make([]byte, i%25)
		r.Read(data)
		if i%2 == 1 {
			v := r.Uint64()
			switch i % 17 {
			case 1:
				v >>= 58
			case 3:
				v >>= 52
			case 5:
				v >>= 37
			case 7:
				v >>= 20
			case 9:
				v >>= 10
			}
			data = append(append([]byte{1, 2}, binary.AppendUvarint(nil, v)...), data...)
		}
		for n := 0; n <= 10; n++ {
			off := min(len(data), i%5)
			x, y := repTCNewReader(data, repTCLimits{}), ma98RefNew(data, repTCLimits{})
			x.pos, y.pos = off, off
			u, e := x.uvarint(n)
			v, f := y.uvarint(n)
			if u != v || ma98E(e) != ma98E(f) || x.pos != y.pos {
				t.Fatal(n, off, i, u, v, e, f, x.pos, y.pos)
			}
			fmt.Fprintf(stable, "%d:%d:%v;", u, x.pos, e)
		}
	}
	t.Logf("scalar cells=%d exact=%x", 8272*11, stable.Sum(nil))
}
func ma98Producer(t testing.TB) []string {
	t.Helper()
	a, e := filepath.Glob(filepath.Join(os.Getenv("MA98_THRIFT"), "*.bin"))
	if e != nil || len(a) < 100 {
		t.Fatal(e, "producer fixtures", len(a))
	}
	return a
}
func ma98Kind(path string) repTCType {
	if strings.HasPrefix(filepath.Base(path), "map") {
		return repTCMap
	}
	return repTCList
}
func ma98read(t testing.TB, p string) []byte {
	t.Helper()
	x, e := os.ReadFile(p)
	if e != nil {
		t.Fatal(e)
	}
	return x
}
func TestMA98Producer(t *testing.T) {
	h := sha256.New()
	total := 0
	for _, n := range ma98Producer(t) {
		b := ma98read(t, n)
		typ := ma98Kind(n)
		p, v := ma98SkipCmp(t, b, typ, repTCLimits{}, 0, 0, 0)
		if p != len(b) {
			t.Fatal(n, p, len(b))
		}
		fmt.Fprintf(h, "%s:%d:%d;", filepath.Base(n), p, v)
		for _, k := range []int{0, 1, 2, len(b) / 3, max(0, len(b)-1), len(b)} {
			for _, l := range []repTCLimits{{}, {MaxDepth: 1}, {MaxDepth: 2, MaxValues: 1}, {MaxDepth: 3, MaxValues: 7}, {MaxValues: 32, MaxFields: 4}, {MaxContainer: 8}, {MaxBinary: 4}} {
				ma98SkipCmp(t, b[:min(k, len(b))], typ, l, 0, 0, 0)
				total++
			}
		}
	}
	t.Logf("independent thrift producer cells=%d exact=%x", total, h.Sum(nil))
}
func FuzzMA98Skip(f *testing.F) {
	f.Add([]byte{9, 0x53, 1, 2, 3, 4, 5})
	f.Add([]byte{11, 2, 0x37, 1, 4, 0, 1, 9, 2, 3, 5, 7, 8, 0, 1, 2, 3, 4, 5, 6, 7, 8})
	f.Add([]byte{12, 0x19, 0x15, 4, 0})
	f.Fuzz(func(t *testing.T, b []byte) {
		if len(b) < 2 || len(b) > 4096 {
			return
		}
		limits := repTCLimits{MaxDepth: int(b[0]%5) + 1, MaxFields: int(b[1]%63) + 1, MaxValues: int(b[1]%127) + 1, MaxContainer: 2048, MaxBinary: 1024}
		ma98SkipCmp(t, b[2:], repTCType(b[0]%13), limits, 0, 0, 0)
	})
}

type ma98Object struct {
	path         string
	data, footer []byte
	headers      [][]byte
}

func ma98Objects(t testing.TB) []ma98Object {
	t.Helper()
	var out []ma98Object
	for _, pat := range strings.Split(os.Getenv("MA98_PARQUET"), ":") {
		files, e := filepath.Glob(pat)
		if e != nil || len(files) == 0 {
			t.Fatal(pat, e)
		}
		for _, path := range files {
			data := ma98read(t, path)
			foot := int(binary.LittleEndian.Uint32(data[len(data)-8:]))
			if foot <= 0 || foot > len(data)-12 {
				t.Fatal(path, "footer")
			}
			o := ma98Object{path: path, data: data, footer: data[len(data)-8-foot : len(data)-8]}
			r := bytes.NewReader(data)
			l := repPQLimits{Hard: true}.norm()
			x, e := repPQOpen(r, int64(len(data)), l)
			if e != nil {
				t.Fatal(path, e)
			}
			for _, g := range x.RowGroups {
				for _, ch := range g.Chunks {
					c := ch
					if e = x.Pages(r, &c, func(p *repPQPage, b []byte) error { o.headers = append(o.headers, bytes.Clone(b)); return nil }); e != nil {
						t.Fatal(path, e)
					}
				}
			}
			out = append(out, o)
		}
	}
	return out
}
func TestMA98NativeMetadata(t *testing.T) {
	objects := ma98Objects(t)
	h := sha256.New()
	for _, f := range objects {
		seen := 0
		p, v := ma98SkipCmp(t, f.footer, repTCStruct, repTCLimits{}, 0, 0, 0)
		if p != len(f.footer) {
			t.Fatal(f.path, p)
		}
		fmt.Fprintf(h, "%s:%d:%d;", filepath.Base(f.path), p, v)
		for _, hdr := range f.headers {
			p, v := ma98SkipCmp(t, hdr, repTCStruct, repTCLimits{}, 0, 0, 0)
			if p != len(hdr) {
				t.Fatal(f.path, p, len(hdr))
			}
			fmt.Fprintf(h, "%d:%d;", p, v)
			seen++
		}
		t.Logf("native %s footer=%d pages=%d", filepath.Base(f.path), len(f.footer), seen)
	}
	t.Logf("native metadata exact hash=%x", h.Sum(nil))
}
func TestMA98NativeRound(t *testing.T) {
	all := ma98Objects(t)
	for _, x := range all {
		if len(x.data) > 6<<20 {
			continue
		} // inspect all headers, cap whole-file lane
		r := bytes.NewReader(x.data)
		lim := repPQLimits{Hard: true}.norm()
		m := map[repPQID][]byte{}
		wire, _, _, e := repPQEncode(r, int64(len(x.data)), repPQOptions{Limits: lim, ColumnClasses: true}, func(_ string, id repPQID, p []byte) error {
			if sha256.Sum256(p) != id {
				t.Fatal("component hash")
			}
			m[id] = bytes.Clone(p)
			return nil
		})
		if e != nil {
			t.Fatal(x.path, e)
		}
		get := func(id repPQID) ([]byte, error) {
			v, ok := m[id]
			if !ok {
				return nil, io.EOF
			}
			return v, nil
		}
		var b bytes.Buffer
		if e = repPQDecode(&b, wire, get, lim); e != nil || !bytes.Equal(b.Bytes(), x.data) {
			t.Fatal(x.path, "whole", e)
		}
		f := sha256.New()
		for _, n := range []int{0, 12, 4093, len(x.data) / 2, len(x.data) - 25} {
			b.Reset()
			w := min(4096, len(x.data)-n)
			if _, e = repPQDecodeRange(&b, wire, get, int64(n), int64(w), lim); e != nil || !bytes.Equal(b.Bytes(), x.data[n:n+w]) {
				t.Fatal(x.path, n, e)
			}
			f.Write(b.Bytes())
		}
		t.Logf("round %s %x parts=%d ranges=%x", filepath.Base(x.path), sha256.Sum256(wire), len(m), f.Sum(nil))
	}
}

var ma98Sink int

func BenchmarkMA98Controls(b *testing.B) {
	for _, p := range ma98Producer(b) {
		n := filepath.Base(p)
		if !strings.Contains(n, "-4096") && !strings.Contains(n, "-15") && !strings.Contains(n, "-32768") {
			continue
		}
		body := ma98read(b, p)
		typ := ma98Kind(n)
		b.Run(n, func(b *testing.B) {
			b.ReportAllocs()
			b.SetBytes(int64(len(body)))
			for b.Loop() {
				r := repTCNewReader(body, repTCLimits{})
				if e := r.Skip(typ); e != nil {
					b.Fatal(e)
				}
				ma98Sink += r.pos + r.values
			}
		})
	}
}
func BenchmarkMA98Native(b *testing.B) {
	for _, p := range ma98Objects(b) {
		if !strings.Contains(p.path, "131072") && !strings.Contains(p.path, "s2-better-v2-262144") && !strings.Contains(p.path, "32x4097") {
			continue
		}
		b.Run(filepath.Base(p.path)+"/footer", func(b *testing.B) {
			b.ReportAllocs()
			b.SetBytes(int64(len(p.footer)))
			for b.Loop() {
				r := bytes.NewReader(p.data)
				v, e := repPQOpen(r, int64(len(p.data)), repPQLimits{})
				if e != nil {
					b.Fatal(e)
				}
				ma98Sink += len(v.Columns)
			}
		})
		b.Run(filepath.Base(p.path)+"/page-headers", func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				for _, h := range p.headers {
					v, e := repPQParsePageHeader(h, repPQLimits{})
					if e != nil {
						b.Fatal(e)
					}
					ma98Sink += int(v.Comp)
				}
			}
		})
	}
}
