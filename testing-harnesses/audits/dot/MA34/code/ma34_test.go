package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"testing"
)

func TestMA34CanonicalLUT(t *testing.T) {
	var tape []byte
	for length := 3; length <= 258; length++ {
		want := 257
		for sym := 258; sym <= 285; sym++ {
			if repDFLengthBase(sym) <= length {
				want = sym
			}
		}
		if length == 258 {
			want = 285
		}
		extra := uint32(length - repDFLengthBase(want))
		sym, e := repIRlengthCode(length)
		if want != sym || e != extra || !repIRcanonical(repDFMatch(sym, e, 0, 0)) {
			t.Fatalf("length %d got %d+%d, want %d+%d", length, sym, e, want, extra)
		}
		tape = append(tape, byte(sym-257), byte(e))
	}
	if repIRcanonical(repDFMatch(284, 31, 0, 0)) {
		t.Fatal("old alternate length-258 spelling was normalized")
	}
	t.Logf("MA34LENGTHS symbols=%d sum=%x", 256, sha256.Sum256(tape))
}

func TestMA34Reset(t *testing.T) {
	for _, p := range repIRProfiles {
		plain := bytes.Repeat([]byte("unit-local probability reset! one/two/three\n"), 120)
		pred := repIRnewPredictor(plain, p.ID)
		a, m := pred.newState(64, 1024)
		prior, esc := *m, *m.esc
		prior.esc = nil
		m.kind[0][0][0].update(1)
		m.idx[0][0][0].update(0)
		m.lenSame[2][2].update(1)
		m.lenUn[0].update(0)
		m.lenMant[1][2].update(1)
		m.esc.prevLen = 258
		m.esc.dext[29][13].update(1)
		b, next := pred.newState(4096, 64) // a's active mutable state must not alias
		other := *next
		other.esc = nil
		if prior != other || esc != *next.esc || m == next || m.esc == next.esc {
			t.Fatalf("profile %d model shares state across active units", p.ID)
		}
		a.release()
		b.release()
		for i := 0; i < 20; i++ {
			v, got := pred.newState(i*8, 1024)
			s := *got
			s.esc = nil
			if prior != s || esc != *got.esc {
				t.Fatalf("profile %d model prior not restored", p.ID)
			}
			got.kind[0][0][1].update(1)
			got.esc.prevLen = i + 1
			v.release()
		}
	}
}

func ma34Encode(tb testing.TB, a ma33Archive, cfg repIRStreamConfig) (*repIRStreamStats, *ma33IR, []byte) {
	tb.Helper()
	h, e := gzipHeaderLen(a.gz)
	if e != nil {
		tb.Fatal(e)
	}
	r := bytes.NewReader(a.gz[h:])
	sink := &ma33IR{}
	st, rest, e := repIREncodeStream(r, cfg, sink)
	if e != nil {
		tb.Fatal(e)
	}
	left, e := io.ReadAll(r)
	if e != nil || !bytes.Equal(append(rest, left...), a.gz[len(a.gz)-8:]) {
		tb.Fatalf("trailer changed: %v", e)
	}
	return st, sink, a.gz[h : len(a.gz)-8]
}

func TestMA34NativeRestart(t *testing.T) {
	for _, a := range ma33Archives(t) {
		if a.name != "multi" && a.name != "text" && a.name != "lua" && a.name != "stored" {
			continue
		}
		for _, target := range []int{512, 16 << 10} {
			if a.name == "lua" && target == 512 {
				continue
			}
			for _, explicit := range []bool{false, true} {
				t.Run(fmt.Sprintf("%s/%d/%t", a.name, target, explicit), func(t *testing.T) {
					cfg := repIRStreamConfig{Workers: 1, Target: target, ExplicitDynamic: explicit, Profile: 7}
					st, sink, wire := ma34Encode(t, a, cfg)
					cfg.Workers = 3
					other, x, _ := ma34Encode(t, a, cfg)
					ph, uh := sink.digests()
					op, ou := x.digests()
					if ph != op || uh != ou || !bytes.Equal(st.Skeleton, other.Skeleton) || !bytes.Equal(st.RangeIndexData, other.RangeIndexData) {
						t.Fatal("changing worker count changed native units or placement")
					}
					ix, e := st.Index()
					if e != nil {
						t.Fatal(e)
					}
					var out bytes.Buffer
					e = repIRReconstructStream(&out, st.Skeleton, func(i int) ([]byte, error) { return sink.units[i], nil }, bytes.NewReader(sink.plain), repIRStreamDecodeOptions{Workers: 3, UnitBits: ix.UnitBits})
					if e != nil || !bytes.Equal(out.Bytes(), wire) {
						t.Fatalf("native restart/replay parity %v", e)
					}
					t.Logf("MA34NATIVE %s target=%d explicit=%t units=%d unitsB=%d plain=%s unitHash=%s skeleton=%x seek=%x full=%x", a.name, target, explicit, st.Units, st.UnitBytes, ph, uh, sha256.Sum256(st.Skeleton), sha256.Sum256(st.RangeIndexData), sha256.Sum256(a.gz))
				})
			}
		}
	}
}

func BenchmarkMA34WindowState(b *testing.B) {
	p := repIRnewPredictor(bytes.Repeat([]byte("a simple synthetic short restart approximately"), 70), 7)
	b.ReportAllocs()
	start := ma33CPU()
	defer ma33ReportCPU(b, start)
	for b.Loop() {
		w, m := p.newState(0, 1024)
		m.kind[0][0][0].update(1)
		m.esc.prevLen = 1
		ma33N += int64(m.esc.prevLen)
		w.release()
	}
}
func BenchmarkMA34HeaderMeta(b *testing.B) {
	var blocks []repIRBlockMeta
	for _, a := range ma33Archives(b) {
		if a.name != "multi" && a.name != "lua" {
			continue
		}
		_, st, e := splitTranslationGzip(a.gz)
		if e != nil {
			b.Fatal(e)
		}
		for _, x := range st.Blocks {
			if x.Kind != repDFDynamic {
				continue
			}
			blocks = append(blocks, repIRBlockMeta{Final: x.Final, Kind: x.Kind, NTokens: len(x.Tokens), HLIT: x.HLIT, HDIST: x.HDIST, HCLEN: x.HCLEN, CLLens: x.CLLens, CLSyms: x.CLSyms})
		}
	}
	if len(blocks) < 5 {
		b.Fatal("insufficient real dynamic headers")
	}
	b.ReportAllocs()
	start := ma33CPU()
	defer ma33ReportCPU(b, start)
	for b.Loop() {
		out := make([]byte, 0, 32<<10)
		for i := range blocks {
			out = repIRencodeBlockMeta(out, &blocks[i], 0)
		}
		ma33N += int64(len(out))
	}
}
func BenchmarkMA34Native(b *testing.B) {
	for _, a := range ma33Archives(b) {
		if a.name != "multi" && a.name != "lua" && a.name != "nginx" {
			continue
		}
		for _, target := range []int{1024, 16 << 10} {
			if a.name == "nginx" && target != 16<<10 {
				continue
			}
			h, e := gzipHeaderLen(a.gz)
			if e != nil {
				b.Fatal(e)
			}
			b.Run(fmt.Sprintf("%s/%d", a.name, target), func(b *testing.B) {
				cfg := repIRStreamConfig{Workers: 1, Target: target, Profile: 7, ExplicitDynamic: true}
				b.ReportAllocs()
				start := ma33CPU()
				defer ma33ReportCPU(b, start)
				for b.Loop() {
					s := &ma33CountSink{}
					r := bytes.NewReader(a.gz[h:])
					st, _, e := repIREncodeStream(r, cfg, s)
					if e != nil || s.n != st.Units || st.PlainLen != int64(s.plain) || int64(s.units) != st.UnitBytes {
						b.Fatalf("native encode %v", e)
					}
				}
			})
		}
	}
}
