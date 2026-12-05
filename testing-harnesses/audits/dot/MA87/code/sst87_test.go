package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"errors"
	"hash/crc32"
	"io"
	"os"
	"path/filepath"
	"testing"
)

type shortSuffix struct{ *ma86Input }

func (r shortSuffix) ReadAt(p []byte, off int64) (int, error) {
	if len(p) == repSSversionedFooterLen {
		return 0, io.EOF
	}
	return r.ma86Input.ReadAt(p, off)
}
func TestMA87Footer(t *testing.T) {
	for _, p := range ma86Tables(t) {
		data, e := os.ReadFile(p)
		if e != nil {
			t.Fatal(e)
		}
		input := &ma86Input{Reader: bytes.NewReader(data)}
		f, e := repSSReadFooter(input, int64(len(data)))
		if e != nil {
			t.Fatal(e)
		}
		enc, e := json.Marshal(f)
		if e != nil {
			t.Fatal(e)
		}
		t.Logf("footer %s size=%d identity=%x accepted=%d calls=%d bytes=%d", filepath.Base(p), len(data), sha256.Sum256(enc), f.Version, input.calls, input.n)
	}
	// A legitimate legacy suffix still parses when the wider ReadAt is not
	// available from a fragment-oriented reader.
	legacy := make([]byte, 64)
	f := legacy[len(legacy)-repSSlegacyFooterLen:]
	copy(f, binary.AppendUvarint(binary.AppendUvarint(binary.AppendUvarint(binary.AppendUvarint(nil, 1), 5), 9), 11))
	binary.LittleEndian.PutUint64(f[40:], repSSlegacyMagic)
	a, e := repSSReadFooter(bytes.NewReader(legacy), int64(len(legacy)))
	if e != nil || a.Family != repSSFamilyLegacy {
		t.Fatalf("legacy %v", e)
	}
	reader := shortSuffix{&ma86Input{Reader: bytes.NewReader(legacy)}}
	b, e := repSSReadFooter(reader, int64(len(legacy)))
	if e != nil || b != a {
		t.Fatalf("fragment footer %v %+v %+v", e, a, b)
	}
	if _, e := repSSReadFooter(bytes.NewReader(legacy[:43]), 43); !errors.Is(e, repSSErrCorrupt) {
		t.Fatalf("short suffix %v", e)
	}
}
func TestMA87Table(t *testing.T) {
	for _, p := range ma86Tables(t) {
		data, e := os.ReadFile(p)
		if e != nil {
			t.Fatal(e)
		}
		input := &ma86Input{Reader: bytes.NewReader(data)}
		table, e := repSSOpen(input, int64(len(data)), repStructuredSSTLimits())
		if e != nil {
			t.Fatal(e)
		}
		j, e := json.Marshal(table)
		if e != nil {
			t.Fatal(e)
		}
		t.Logf("table %s size=%d blocks=%d metadata=%d identity=%x calls=%d bytes=%d", filepath.Base(p), len(data), len(table.Blocks), len(table.Meta), sha256.Sum256(j), input.calls, input.n)
	}
}
func TestMA87RecipeValidation(t *testing.T) {
	p := filepath.Join(os.Getenv("MA86_ASSETS"), "go-plain-1.sst")
	data, e := os.ReadFile(p)
	if e != nil {
		t.Fatal(e)
	}
	call, r := ma86Bridge(t, data)
	got, e := repSCsstRecipe(call)
	if e != nil {
		t.Fatal(e)
	}
	a, gotStats := got.Marshal()
	b, wantStats := r.Marshal()
	if !bytes.Equal(a, b) || gotStats != wantStats {
		t.Fatalf("recipe wire or byte-classification changed: %+v vs %+v", gotStats, wantStats)
	}
	for _, name := range []string{"short-members", "extra-head", "unstored", "wrong-size"} {
		t.Run(name, func(t *testing.T) {
			o := *call.Rep
			c := *call
			c.Rep = &o
			want := repSSErrRecipe
			switch name {
			case "short-members":
				o.Members = o.Members[:len(o.Members)-1]
			case "extra-head":
				o.Recipe = append(bytes.Clone(o.Recipe), 0)
			case "unstored":
				o.Members = append([]repMember(nil), o.Members...)
				o.Members[0].Role = repBody
				want = errRepCorrupt
			case "wrong-size":
				o.Size--
				want = errRepCorrupt
			}
			if _, e := repSCsstRecipe(&c); !errors.Is(e, want) {
				t.Fatalf("%s %v want %v", name, e, want)
			}
		})
	}
}
func ma87MetaBytes(t *testing.T, id uint32) []byte {
	t.Helper()
	var w repSSBlockWriter
	for i, k := range []string{"alphabet:one", "alphabet:two", "alphabet:three", "beta:two", "beta:three"} {
		if e := w.Add([]byte(k), []byte{byte(i)}, i%3 == 0, -1); e != nil {
			t.Fatal(e)
		}
	}
	data := bytes.Clone(w.Finish())
	if id != 0 {
		// Simulate a bad local restart offset; no consumer is allowed to see an
		// otherwise valid-looking prefix. This does not exercise a service target.
		binary.LittleEndian.PutUint32(data[len(data)-8:], id)
	}
	data = append(data, repSSCompNone)
	ck := crc32.Checksum(data, repSScastagnoli)
	return binary.LittleEndian.AppendUint32(data, (ck>>15|ck<<17)+0xa282ead8)
}
func TestMA87MetadataCallbacks(t *testing.T) {
	for _, bad := range []uint32{0, 1, 555555} {
		data := ma87MetaBytes(t, bad)
		observed := 0
		e := repSSwalkMeta(bytes.NewReader(data), int64(len(data)), repSSHandle{Off: 0, Size: uint64(len(data) - repSStrailerLen)}, repSSCksumCRC32, repStructuredSSTLimits(), func(key, val []byte, restart bool) error {
			if !bytes.HasPrefix(key, []byte("alphabet:")) && !bytes.HasPrefix(key, []byte("beta:")) {
				t.Fatal("wrong full key")
			}
			if len(val) != 1 || int(val[0]) != observed || restart != (observed%3 == 0) {
				t.Fatal("wrong restart callback")
			}
			observed++
			return nil
		})
		if bad == 0 && (e != nil || observed != 5) {
			t.Fatalf("valid %d %v", observed, e)
		}
		if bad != 0 && (e == nil || observed != 0) {
			t.Fatalf("prefix escaped callback %d %v", observed, e)
		}
	}
}

func BenchmarkMA87(b *testing.B) {
	names := []string{"go-plain-1.sst", "sqlite-zstd-1.sst", "rocksdb_lz4_small.sst"}
	if os.Getenv("MA87_BIG") != "" {
		names = append(names, "go-big-plain-1.sst", "go-big-plain-2.sst")
	}
	for _, name := range names {
		dir := os.Getenv("MA87_ASSETS")
		if len(name) > 6 && name[:7] == "go-big-" {
			dir = os.Getenv("MA87_BIG")
		}
		data, e := os.ReadFile(filepath.Join(dir, name))
		if e != nil {
			b.Fatal(e)
		}
		b.Run(name+"/footer", func(b *testing.B) {
			rd := &ma86Input{Reader: bytes.NewReader(data)}
			b.ReportAllocs()
			for j := 0; j < b.N; j++ {
				if _, e := repSSReadFooter(rd, int64(len(data))); e != nil {
					b.Fatal(e)
				}
			}
			b.ReportMetric(float64(rd.calls)/float64(b.N), "calls/op")
			b.ReportMetric(float64(rd.n)/float64(b.N), "source-B/op")
		})
		b.Run(name+"/open", func(b *testing.B) {
			rd := &ma86Input{Reader: bytes.NewReader(data)}
			b.ReportAllocs()
			for j := 0; j < b.N; j++ {
				if _, e := repSSOpen(rd, int64(len(data)), repStructuredSSTLimits()); e != nil {
					b.Fatal(e)
				}
			}
			b.ReportMetric(float64(rd.calls)/float64(b.N), "calls/op")
			b.ReportMetric(float64(rd.n)/float64(b.N), "source-B/op")
		})
		b.Run(name+"/recipe", func(b *testing.B) {
			root, _ := ma86Bridge(b, data)
			b.ReportAllocs()
			b.ResetTimer()
			for j := 0; j < b.N; j++ {
				if _, e := repSCsstRecipe(root); e != nil {
					b.Fatal(e)
				}
			}
		})
	}
}

func TestMA87Trailers(t *testing.T) {
	for _, n := range []int{0, 1, 3, 64, 257, 4096} {
		for _, mixed := range []bool{false, true} {
			tr := make([]uint64, n)
			for i := range tr {
				kind := uint64(1)
				if mixed {
					kind = uint64(i % 12)
				}
				tr[i] = uint64((i*17+i%7)%(n+1))<<8 | kind
			}
			raw := repSSappendTrailers(nil, tr)
			r := &repSSrd{b: raw}
			got := repSSreadTrailers(r, n)
			if r.err != nil || r.pos != len(raw) || len(got) != n {
				t.Fatal("length / receipt", n, r.err, r.pos)
			}
			for i := range got {
				if got[i] != tr[i] {
					t.Fatalf("trailer %d/%d", i, n)
				}
			}
			if n != 0 {
				r = &repSSrd{b: raw[:len(raw)-1]}
				repSSreadTrailers(r, n)
				if r.err == nil {
					t.Fatal("short trailers accepted")
				}
			}
		}
	}
}

func BenchmarkMA87Trailers(b *testing.B) {
	for _, k := range []string{"constant", "alternating"} {
		tr := make([]uint64, 8192)
		for i := range tr {
			kind := uint64(1)
			if k == "alternating" {
				kind += uint64(i & 1)
			}
			tr[i] = uint64(i*7)<<8 | kind
		}
		raw := repSSappendTrailers(nil, tr)
		b.Run(k, func(b *testing.B) {
			b.ReportAllocs()
			b.SetBytes(int64(len(raw)))
			for i := 0; i < b.N; i++ {
				r := &repSSrd{b: raw}
				x := repSSreadTrailers(r, len(tr))
				if r.err != nil || len(x) != len(tr) {
					b.Fatal(r.err)
				}
			}
		})
	}
}
