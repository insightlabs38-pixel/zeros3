package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"hash/crc32"
	"io"
	"math/rand"
	"os"
	"path/filepath"
	"testing"
)

var ma96Modes = []uint8{repPQCompSnapRef, repPQCompSnapCPP, repPQCompSnapCPP5, repPQCompSnapCRC}
var ma96Names = []string{"reference", "cpp14", "cpp15", "crc15"}
var ma96Native = []string{"snap-1.0-131072.parquet", "snap-1.0-524288.parquet", "snap-2.0-131072.parquet", "snap-2.0-524288.parquet"}

func ma96Read(t testing.TB, n string) []byte {
	t.Helper()
	b, e := os.ReadFile(filepath.Join(os.Getenv("MA96_ASSETS"), n))
	if e != nil {
		t.Fatal(e)
	}
	return b
}
func ma96Pattern(n, k int) []byte {
	p := make([]byte, n)
	r := rand.New(rand.NewSource(int64(96001 + 17*k)))
	if k == 0 {
		r.Read(p)
		return p
	}
	for i := range p {
		switch k {
		case 1:
			p[i] = byte(i % 5)
		case 2:
			if i%4096 < 64 {
				p[i] = byte(r.Intn(255))
			} else {
				p[i] = byte((i / 257) % 7)
			}
		case 3:
			p[i] = byte(((i / 257) ^ i) % 83)
			if i%521 > 77 {
				p[i] = byte(i % 4)
			}
		}
	}
	return p
}
func TestMA96ExactPredictors(t *testing.T) {
	all := make([]int, 0, 302)
	for i := 0; i <= 257; i++ {
		all = append(all, i)
	}
	all = append(all, 511, 512, 513, 1023, 1024, 1025, 4095, 4096, 4097, 16383, 16384, 16385, 32767, 32768, 32769, 65534, 65535, 65536, 65537, 65552, 65553, 131071, 131072, 131073, 263333)
	d := sha256.New()
	c := repPQNewCompressor(repPQCodecSnappy, repPQLimits{}.norm())
	for _, n := range all {
		for seed := 0; seed < 4; seed++ {
			src := ma96Pattern(n, seed)
			for _, m := range ma96Modes {
				expect := repSNEncodeFragments(src, repPQsnapEncoder(m))
				got, e := c.Replay(repPQCompRec{ID: m}, src)
				if e != nil || !bytes.Equal(got, expect) {
					t.Fatal(n, seed, m, e, "native replay")
				}
				o, _, e := repSNParse(got, repSNLimits{})
				if e != nil || !bytes.Equal(o, src) {
					t.Fatal(n, seed, m, e, "raw decode")
				}
				fmt.Fprintf(d, "%d:%d:%d/%x;", n, seed, m, sha256.Sum256(got))
			}
		}
	}
	t.Logf("predictors cells=%d fingerprint=%x", len(all)*4*len(ma96Modes), d.Sum(nil))
}
func ma96CRC(u, mask uint32) uint32 {
	var b [4]byte
	binary.LittleEndian.PutUint32(b[:], u)
	return (^crc32.Update(^(2*mask), repSNcastagnoli, b[:]) >> 1) & mask
}
func TestMA96IndependentCRC(t *testing.T) {
	for n := 16; n <= 65536; n = n*2 + 1 {
		for k := 0; k < 4; k++ {
			src := ma96Pattern(n, k)
			for _, top := range []uint{11, 14, 15} {
				a := repSNEncodeCPPCRC(top)(src)
				b := repSNencodeCPPHash(src, top, ma96CRC)
				if !bytes.Equal(a, b) {
					t.Fatal(n, k, top)
				}
			}
		}
	}
}

type ma96Physical struct {
	name        string
	p           repPQPage
	raw, packed []byte
}

func ma96Pages(t testing.TB, name string) []ma96Physical {
	t.Helper()
	x := ma96Read(t, name)
	r := bytes.NewReader(x)
	l := repPQLimits{Hard: true}.norm()
	f, e := repPQOpen(r, int64(len(x)), l)
	if e != nil {
		t.Fatal(e)
	}
	var out []ma96Physical
	for _, rg := range f.RowGroups {
		for _, cc := range rg.Chunks {
			c := cc
			e := f.Pages(r, &c, func(p *repPQPage, _ []byte) error {
				if p.Type == repPQPageDataV2 && !p.IsComp {
					return nil
				}
				pack, e := repPQReadPayload(r, p)
				if e != nil {
					return e
				}
				if p.Type == repPQPageDataV2 {
					pack = pack[int(p.RepLen)+int(p.DefLen):]
				}
				raw, _, e := repSNParse(pack, repSNLimits{})
				if e != nil {
					return e
				}
				out = append(out, ma96Physical{f.Columns[c.Col].Name, *p, raw, pack})
				return nil
			})
			if e != nil {
				t.Fatal(name, c.Col, e)
			}
		}
	}
	return out
}
func TestMA96PhysicalProducers(t *testing.T) {
	for _, f := range ma96Native {
		c := repPQNewCompressor(repPQCodecSnappy, repPQLimits{Hard: true})
		count := map[uint8]int{}
		multi := 0
		sum := sha256.New()
		for _, p := range ma96Pages(t, f) {
			d, r, e := c.Analyze(p.packed, int64(len(p.raw)))
			if e != nil || !bytes.Equal(d, p.raw) {
				t.Fatal(f, p.name, e)
			}
			got, e := c.Replay(r, d)
			if e != nil || !bytes.Equal(got, p.packed) {
				t.Fatal(f, p.name, e)
			}
			count[r.ID]++
			if len(p.raw) > repSNFragmentSize {
				multi++
			}
			fmt.Fprintf(sum, "%s/%d/%d/%x;", p.name, p.p.Off, r.ID, sha256.Sum256(got))
			c.NoPredict = true
			_, r, e = c.Analyze(p.packed, int64(len(p.raw)))
			c.NoPredict = false
			if e != nil || r.ID != repPQCompSnapCmds {
				t.Fatal("fallback", f, p.name, e)
			}
			again, e := c.Replay(r, d)
			if e != nil || !bytes.Equal(again, p.packed) {
				t.Fatal("fallback bytes", f, p.name, e)
			}
		}
		if multi == 0 {
			t.Fatal("missing native multifragment pages", f)
		}
		t.Logf("physical %s profiles=%v multiframe=%d exact=%x", f, count, multi, sum.Sum(nil))
	}
	for _, f := range []string{"fare", "mixed", "pressure"} {
		body := ma96Read(t, f+".body")
		comp := ma96Read(t, f+".snappy")
		c := repPQNewCompressor(repPQCodecSnappy, repPQLimits{})
		d, r, e := c.Analyze(comp, int64(len(body)))
		if e != nil || !bytes.Equal(d, body) {
			t.Fatal(f, e)
		}
		exact, e := c.Replay(r, d)
		if e != nil || !bytes.Equal(exact, comp) {
			t.Fatal(f, e)
		}
		t.Logf("libsnappy %s original=%d stored=%d profile=%d bytes=%x", f, len(body), len(comp), r.ID, sha256.Sum256(exact))
	}
}
func TestMA96NativeObject(t *testing.T) {
	for _, f := range ma96Native {
		orig := ma96Read(t, f)
		lim := repPQLimits{Hard: true}.norm()
		for _, m := range []repPQCutMode{repPQCutContent, repPQCutPage, repPQCutFixed} {
			w, sz, st, mem, order := ma92encode(t, orig, repPQOptions{Cut: m, FixedCount: 509, ColumnClasses: true, Limits: lim})
			get := func(id repPQID) ([]byte, error) {
				x, ok := mem[id]
				if !ok {
					return nil, io.EOF
				}
				return x, nil
			}
			var b bytes.Buffer
			if e := repPQDecode(&b, w, get, lim); e != nil || !bytes.Equal(b.Bytes(), orig) {
				t.Fatal(f, m, e)
			}
			for _, at := range []int{0, 4, len(orig)/3 - 1, len(orig)/2 + 7, len(orig) - 8193, len(orig) - 1, len(orig)} {
				b.Reset()
				l := min(len(orig)-at, 4096)
				if _, e := repPQDecodeRange(&b, w, get, int64(at), int64(l), lim); e != nil || !bytes.Equal(b.Bytes(), orig[at:at+l]) {
					t.Fatal(f, m, at, e)
				}
			}
			t.Logf("native %s mode=%d wire=%x member_order=%x bytes=%d logical=%d", f, m, sha256.Sum256(w), order, sz.Total(), st.LogicalChunks)
		}
	}
}

var ma96Sink int

func BenchmarkMA96Bodies(b *testing.B) {
	for _, f := range []string{"fare", "pressure", "mixed"} {
		src := ma96Read(b, f+".body")
		packed := ma96Read(b, f+".snappy")
		for i, m := range ma96Modes {
			b.Run(f+"/"+ma96Names[i]+"/replay", func(b *testing.B) {
				b.ReportAllocs()
				b.SetBytes(int64(len(src)))
				c := repPQNewCompressor(repPQCodecSnappy, repPQLimits{})
				for b.Loop() {
					v, e := c.Replay(repPQCompRec{ID: m}, src)
					if e != nil {
						b.Fatal(e)
					}
					ma96Sink += len(v)
				}
			})
		}
		for _, wrong := range []bool{false, true} {
			b.Run(fmt.Sprintf("%s/analyze-wrong-first-%v", f, wrong), func(b *testing.B) {
				b.ReportAllocs()
				b.SetBytes(int64(len(src)))
				c := repPQNewCompressor(repPQCodecSnappy, repPQLimits{})
				for b.Loop() {
					if wrong {
						c.last = repPQCompSnapRef
					}
					v, _, e := c.Analyze(packed, int64(len(src)))
					if e != nil {
						b.Fatal(e)
					}
					ma96Sink += len(v)
				}
			})
		}
	}
}
func BenchmarkMA96Round(b *testing.B) {
	for _, f := range []string{ma96Native[0], ma96Native[3]} {
		d := ma96Read(b, f)
		lim := repPQLimits{Hard: true}.norm()
		o := repPQOptions{Limits: lim, ColumnClasses: true}
		w, _, _, mem, _ := ma92encode(b, d, o)
		get := func(id repPQID) ([]byte, error) {
			v, ok := mem[id]
			if !ok {
				return nil, io.EOF
			}
			return v, nil
		}
		b.Run(f+"/ingest", func(b *testing.B) {
			b.ReportAllocs()
			b.SetBytes(int64(len(d)))
			for b.Loop() {
				if _, _, _, e := repPQEncode(bytes.NewReader(d), int64(len(d)), o, func(string, repPQID, []byte) error { return nil }); e != nil {
					b.Fatal(e)
				}
			}
		})
		b.Run(f+"/whole", func(b *testing.B) {
			b.ReportAllocs()
			b.SetBytes(int64(len(d)))
			for b.Loop() {
				if e := repPQDecode(io.Discard, w, get, lim); e != nil {
					b.Fatal(e)
				}
			}
		})
		b.Run(f+"/range4k", func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				if _, e := repPQDecodeRange(io.Discard, w, get, int64(len(d)/2), 4096, lim); e != nil {
					b.Fatal(e)
				}
			}
		})
	}
}
func FuzzMA96CanonicalFragments(f *testing.F) {
	f.Add([]byte{0, 2, 19, 255, 0, 0, 0, 255, 4})
	f.Add([]byte{3, 0, 0, 9, 9, 2, 7, 18, 82})
	f.Add([]byte{1, 128, 10, 30, 17})
	f.Fuzz(func(t *testing.T, b []byte) {
		if len(b) < 2 || len(b) > 6401 {
			return
		}
		m := ma96Modes[int(b[0])%len(ma96Modes)]
		src := b[1:]
		c := repPQNewCompressor(repPQCodecSnappy, repPQLimits{})
		p, e := c.Replay(repPQCompRec{ID: m}, src)
		if e != nil || !bytes.Equal(p, repSNEncodeFragments(src, repPQsnapEncoder(m))) {
			t.Fatal(m, e)
		}
		r, _, e := repSNParse(p, repSNLimits{})
		if e != nil || !bytes.Equal(r, src) {
			t.Fatal(m, e)
		}
	})
}
