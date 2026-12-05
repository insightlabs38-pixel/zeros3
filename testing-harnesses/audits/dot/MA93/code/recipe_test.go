package main

import (
	"bytes"
	"compress/flate"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type ma93Source struct {
	data         map[repPQID][]byte
	calls, bytes int64
}

func (m *ma93Source) Size(id [32]byte) (int64, error) {
	b, ok := m.data[id]
	if !ok {
		return 0, io.EOF
	}
	return int64(len(b)), nil
}
func (m *ma93Source) ReadAt(id [32]byte, d []byte, off int64) (int, error) {
	b, ok := m.data[id]
	if !ok || off >= int64(len(b)) {
		return 0, io.EOF
	}
	n := copy(d, b[off:])
	m.calls++
	m.bytes += int64(n)
	if n != len(d) {
		return n, io.EOF
	}
	return n, nil
}

type ma93Case struct {
	name, dir string
	cut       repPQCutMode
	explicit  bool
}

var ma93Cases = []ma93Case{
	{"bss-1.0-NONE.parquet", "MA92_ASSETS", repPQCutContent, false},
	{"dict-2.0-SNAPPY.parquet", "MA92_ASSETS", repPQCutFixed, true},
	{"rle-2.0-SNAPPY.parquet", "MA92_ASSETS", repPQCutContent, false},
	{"bss-2.0-LZ4.parquet", "MA92_ASSETS", repPQCutPage, false},
	{"alp_extended.zstd.parquet", "MA92_ASSETS", repPQCutRecord, false},
	{"arrow-32x4097-64page-snappy.parquet", "MA93_ASSETS", repPQCutContent, false},
	{"nyc-green-2025-01.parquet", "LR52_ASSETS", repPQCutContent, false},
	{"arrow-256w-256rg-1idx-snappy.parquet", "LR52_ASSETS", repPQCutContent, false},
	{"pa_brotli.parquet", "MA93_BROTLI", repPQCutContent, false},
	{"pa_brotli_q6.parquet", "MA93_BROTLI", repPQCutPage, false},
	{"stream-py-flush-q9.parquet", "MA93_ASSETS", repPQCutRecord, true},
	{"archive-delta-snappy.parquet", "MA93_DELTA", repPQCutFixed, true},
}

type ma93Fixture struct {
	src, recipe []byte
	r           *repPQRecipe
	c           *repCall
	size        repPQSizes
}

func ma93Make(t testing.TB, x ma93Case) ma93Fixture {
	t.Helper()
	src, e := os.ReadFile(filepath.Join(os.Getenv(x.dir), x.name))
	if e != nil {
		t.Fatal(e)
	}
	got := map[repPQID][]byte{}
	lim := repStructuredParquetLimits()
	lim.Hard = true
	rec, size, _, e := repPQEncode(bytes.NewReader(src), int64(len(src)), repPQOptions{Limits: lim, NoPredict: x.explicit, Cut: x.cut, FixedCount: 257, Target: 2048, ColumnClasses: true},
		func(_ string, id repPQID, b []byte) error {
			if id != sha256.Sum256(b) {
				return errors.New("component digest")
			}
			if _, ok := got[id]; !ok {
				got[id] = bytes.Clone(b)
			}
			return nil
		})
	if e != nil {
		t.Fatal(x.name, e)
	}
	r, e := repPQParseRecipe(rec, lim)
	if e != nil {
		t.Fatal(e)
	}
	mem := make([]repMember, len(r.Digests))
	for i, id := range r.Digests {
		mem[i] = repMember{SHA: id, Size: int64(len(got[id])), Role: repStored}
	}
	head := len(rec) - 32*len(mem)
	c := &repCall{Rep: &repObject{Kind: repKindParquet, Size: int64(len(src)), Members: mem, Recipe: bytes.Clone(rec[:head])}, env: &repEnv{Src: &ma93Source{data: got}, Limits: repProdLimits}}
	return ma93Fixture{src, rec, r, c, size}
}
func ma93Wire(t testing.TB, f ma93Fixture) ([]byte, repPQSizes) {
	t.Helper()
	if f.r.Ver == repPQrecipeVersionStream {
		for i := range f.r.Segs {
			s := &f.r.Segs[i]
			if s.Comp == repPQCompLZ4Rec {
				q := f.c.env.Src.(*ma93Source).data[f.r.Digests[s.CompMember]]
				s.Stream = len(q) != 0 && q[0] == repPQbrStreamTag
			}
		}
	}
	wire, sz := f.r.Marshal()
	if !bytes.Equal(wire, f.recipe) || sz != f.size || sz.Total() != int64(len(wire)) {
		t.Fatalf("remarshal %d %v vs %v equal=%v bytes=%d/%d", f.r.Ver, sz, f.size, bytes.Equal(wire, f.recipe), len(wire), len(f.recipe))
	}
	return wire, sz
}
func TestMA93WholeRangesAndExpand(t *testing.T) {
	for _, x := range ma93Cases {
		f := ma93Make(t, x)
		wire, sz := ma93Wire(t, f)
		var b bytes.Buffer
		f.c.W = &b
		if e := (repSCparquetDecoder{}).Decode(f.c); e != nil || !bytes.Equal(b.Bytes(), f.src) {
			t.Fatal("whole", x.name, e)
		}
		rangeStats := sha256.New()
		for _, i := range []int{0, 4, len(f.src) / 7, len(f.src) / 2, len(f.src) * 8 / 9, len(f.src) - 127, len(f.src)} {
			for _, want := range []int{1, 128, 4096} {
				n := min(want, len(f.src)-i)
				b.Reset()
				g, e := repSCParquetRangeTo(f.c, &b, int64(i), int64(n))
				if e != nil || !bytes.Equal(b.Bytes(), f.src[i:i+n]) {
					t.Fatal(x.name, i, n, e)
				}
				fmt.Fprintf(rangeStats, "%x/%+v;", sha256.Sum256(b.Bytes()), g)
			}
		}
		a := sha256.New()
		count := 0
		if e := (repSCparquetDecoder{}).Expand(f.c, func(id [32]byte) { a.Write(id[:]); count++ }); e != nil {
			t.Fatal(e)
		}
		enc, _ := json.Marshal(sz)
		t.Logf("exact %s ver=%d pages=%d members=%d recipe=%x account=%x leaves=%d/%x ranges=%x", x.name, f.r.Ver, len(f.r.Segs), len(f.r.Digests), sha256.Sum256(wire), sha256.Sum256(enc), count, a.Sum(nil), rangeStats.Sum(nil))
	}
}
func TestMA93RoleSizeLimits(t *testing.T) {
	f := ma93Make(t, ma93Cases[1])
	o := *f.c.Rep
	lim := repStructuredParquetLimits()
	for _, try := range []struct {
		what  string
		alter func()
	}{
		{"size", func() { f.c.Rep.Size++ }},
		{"member role", func() { f.c.Rep.Members = append([]repMember(nil), o.Members...); f.c.Rep.Members[0].Role = repBody }},
		{"missing member", func() { f.c.Rep.Members = o.Members[:len(o.Members)-1] }},
		{"short head", func() { f.c.Rep.Recipe = f.c.Rep.Recipe[:len(f.c.Rep.Recipe)-1] }},
	} {
		*f.c.Rep = o
		try.alter()
		m := f.c.env.Src.(*ma93Source)
		a := m.calls
		b := new(bytes.Buffer)
		if _, e := repSCParquetRangeTo(f.c, b, 0, 1); e == nil || b.Len() != 0 || m.calls != a {
			t.Fatal(try.what, e, b.Len(), m.calls-a)
		}
	}
	for _, try := range []repPQLimits{{MaxColumns: 1}, {MaxPages: 1}, {MaxHeader: 8}} {
		if _, e := repPQParseRecipe(f.recipe, try); !errors.Is(e, repPQErrRecipe) {
			t.Fatalf("explicit limit %+v %v", try, e)
		}
	}
	exact, e := repPQParseRecipe(f.recipe, lim)
	if e != nil || exact.Size != int64(len(f.src)) {
		t.Fatal(e)
	}
}
func TestMA93Ownership(t *testing.T) {
	f := ma93Make(t, ma93Cases[0])
	for i, x := range f.r.Segs {
		if x.Page == nil {
			continue
		}
		for j := i + 1; j < len(f.r.Segs) && j < i+7; j++ {
			if f.r.Segs[j].Page == x.Page {
				t.Fatal("page storage aliased", i, j)
			}
		}
		p, e := repPQParsePageHeader(x.Hdr, repStructuredParquetLimits())
		if e != nil || *p != *x.Page {
			t.Fatal(i, e)
		}
		if p == x.Page {
			t.Fatal("public result shares slab")
		}
	}
}

var ma93Metric uint64

func BenchmarkMA93(b *testing.B) {
	for _, x := range []ma93Case{ma93Cases[1], ma93Cases[3], ma93Cases[5], ma93Cases[7], ma93Cases[9]} {
		if pick := os.Getenv("MA93_ONLY"); pick != "" && !strings.Contains(x.name, pick) {
			continue
		}
		f := ma93Make(b, x)
		ma93Wire(b, f)
		lim := repStructuredParquetLimits()
		b.Run(x.name+"/parse", func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				r, e := repPQParseRecipe(f.recipe, lim)
				if e != nil {
					b.Fatal(e)
				}
				ma93Metric += r.Cols[0].V.total
			}
		})
		b.Run(x.name+"/marshal", func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				p, _ := f.r.Marshal()
				ma93Metric += uint64(len(p))
			}
		})
		b.Run(x.name+"/range4k", func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				c := *f.c
				c.declared = nil
				_, e := repSCParquetRangeTo(&c, io.Discard, 4, 4096)
				if e != nil {
					b.Fatal(e)
				}
				ma93Metric++
			}
		})
		b.Run(x.name+"/range-tail", func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				c := *f.c
				c.declared = nil
				_, e := repSCParquetRangeTo(&c, io.Discard, int64(len(f.src)-min(4096, len(f.src))), int64(min(4096, len(f.src))))
				if e != nil {
					b.Fatal(e)
				}
			}
		})
		b.Run(x.name+"/expand", func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				c := *f.c
				c.declared = nil
				if e := (repSCparquetDecoder{}).Expand(&c, func(id [32]byte) { ma93Metric += uint64(id[0]) }); e != nil {
					b.Fatal(e)
				}
			}
		})
	}
}
func ma93flate(b []byte) int {
	var w bytes.Buffer
	c, _ := flate.NewWriter(&w, 1)
	c.Write(b)
	c.Close()
	return w.Len()
}
func TestMA93HeaderInventory(t *testing.T) {
	for _, x := range ma93Cases {
		f := ma93Make(t, x)
		seen := map[string]int{}
		bytesWire := 0
		bytesDict := 0
		pages := 0
		var h, payload, refs []byte
		for _, s := range f.r.Segs {
			if s.Page == nil {
				continue
			}
			pages++
			k := string(s.Hdr)
			before := len(h)
			h = binary.AppendUvarint(h, uint64(len(k)))
			h = append(h, k...)
			bytesWire += len(h) - before
			ix, ok := seen[k]
			if !ok {
				ix = len(seen)
				seen[k] = ix
				payload = binary.AppendUvarint(payload, uint64(len(k)))
				payload = append(payload, k...)
			}
			refs = binary.AppendUvarint(refs, uint64(ix))
		}
		bytesDict = len(payload) + len(refs) + 8
		t.Logf("headers %s wide=%d unique=%d original=%d dictionary=%d packed-original=%d packed-split=%d head=%d", x.name, pages, len(seen), bytesWire, bytesDict, ma93flate(h), ma93flate(payload)+ma93flate(refs)+8, len(f.c.Rep.Recipe))
	}
}
