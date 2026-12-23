package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
	"math"
	"math/rand/v2"
	"slices"
	"testing"
)

// df139Odd are bit patterns that arithmetic on floats would not bring back: signed zeros, infinities, NaNs with payloads,
// denormals and the ends of the integer range.
var df139Odd = []uint64{0, 1 << 63, 0x7ff0000000000000, 0xfff0000000000000, 0x7ff8000000000001, 0xfff4000000000abc, 1, 1<<63 | 1,
	0x7e37e43c8800759c, 0x3fb999999999999a, 0x7f800000, 0xff800000, 0x7fc00001, 0x80000000, 1 << 31, ^uint64(0)}

// df139Array is n elements of w bytes from f, after ph bytes of something else.
func df139Array(n, w, ph int, be bool, f func(i int) uint64) []byte {
	p := bytes.Repeat([]byte{0xee}, ph)
	for i := range n {
		var b [8]byte
		if be {
			binary.BigEndian.PutUint64(b[:], f(i)<<(64-8*w))
			p = append(p, b[:w]...)
		} else {
			binary.LittleEndian.PutUint64(b[:], f(i))
			p = append(p, b[:w]...)
		}
	}
	return p
}

func df139Exact(t *testing.T, p []byte, s nxShape) int {
	t.Helper()
	z := new(nxEncoder).encode(nil, p, s)
	out := bytes.Repeat([]byte{0xa5}, len(p)+8)
	if !nxDecode(out[:len(p):len(p)], z) || !bytes.Equal(out[:len(p)], p) {
		t.Fatalf("%d bytes do not come back: %+v", len(p), s)
	}
	if !bytes.Equal(out[len(p):], bytes.Repeat([]byte{0xa5}, 8)) {
		t.Fatal("wrote past the end")
	}
	return len(z)
}

// TestDF139EveryShapeIsExact codes every kind of bytes in every shape, whether the search would choose it or not: a
// record of numbers read as the wrong type is still the same bytes.
func TestDF139EveryShapeIsExact(t *testing.T) {
	r := rand.New(rand.NewPCG(1, 139))
	picked := 0
	for iter := range 2500 {
		w, ph := 1<<r.IntN(4), r.IntN(8)
		be, n := r.IntN(2) == 0, 2+r.IntN(1500)
		p := df139Array(n, w, ph, be, func(i int) uint64 {
			switch iter % 5 {
			case 0:
				return r.Uint64()
			case 1:
				return df139Odd[r.IntN(len(df139Odd))]
			case 2:
				return uint64(int64(1000*math.Sin(float64(i)/90))) * 12
			case 3:
				if r.IntN(20) == 0 {
					return df139Odd[r.IntN(len(df139Odd))]
				}
				if w == 4 {
					return uint64(math.Float32bits(float32(r.IntN(2000)-1000) / 100))
				}
				return math.Float64bits(float64(r.IntN(2000)-1000) / 100)
			}
			return uint64(i/7*3 + i%7*1000)
		})
		s := nxShape{w: 1 << r.IntN(4), be: r.IntN(2) == 0, pred: r.IntN(5), l: 1 + r.IntN(20), m: 1 + r.IntN(max(1, n/2)), dec: r.IntN(11), mp: r.IntN(3)}
		if s.ph = r.IntN(s.w); s.pred == nxNone {
			s.l = 0
		}
		if len(p) < max(s.ph+s.w, s.l, s.m) { // the decoder refuses distances longer than the record
			continue
		}
		if s.w < 4 {
			s.mp %= 2
		}
		df139Exact(t, p, s)
		if s, ok := new(nxEncoder).pick(p, len(p)); ok {
			df139Exact(t, p, s)
			picked++
		}
	}
	if picked < 200 {
		t.Fatalf("the search chose a shape %d times", picked)
	}
}

func df139Terrain(n, row int) func(i int) uint64 {
	r := rand.New(rand.NewPCG(7, 139))
	h := make([]float64, row)
	return func(i int) uint64 {
		x := i % row
		h[x] = .97*h[x] + 40*math.Sin(float64(x)/60) + r.NormFloat64()*2
		return uint64(uint16(int16(h[x])))
	}
}

// TestDF139Search: the layout is found from the bytes, wherever the record starts, and only where there is one.
func TestDF139Search(t *testing.T) {
	r := rand.New(rand.NewPCG(3, 139))
	walk := 0.0
	step := func(int) uint64 { walk += r.NormFloat64(); return uint64(math.Float32bits(float32(20 + walk/50))) }
	for _, c := range []struct {
		name  string
		p     []byte
		w     int
		be    bool
		mp    int
		l, m  int
		ratio float64
	}{
		{"big-endian grid", df139Array(30000, 2, 1, true, df139Terrain(30000, 1201)), 2, true, -1, 1, 1201, .45},
		{"float walk", df139Array(16000, 4, 3, false, step), 4, false, -1, 1, 0, .75},
		{"12 channels", df139Array(24000, 2, 0, false, func(i int) uint64 {
			return uint64(uint16(int16(float64(300*(i%12)) + 200*math.Sin(float64(i/12)/40+float64(i%12)) + r.NormFloat64()*3)))
		}), 2, false, -1, 12, 0, .4},
		{"decimals", df139Array(8000, 8, 5, false, func(int) uint64 { return math.Float64bits(float64(r.IntN(100000)) / 1000) }), 8, false, nxDec, 0, 0, .3},
	} {
		s, ok := new(nxEncoder).pick(c.p, len(c.p))
		if !ok || s.w != c.w || s.be != c.be || c.mp >= 0 && s.mp != c.mp || c.l > 0 && s.l != c.l || c.m > 0 && s.m != c.m {
			t.Errorf("%s: %v %+v", c.name, ok, s)
			continue
		}
		if n := df139Exact(t, c.p, s); float64(n) > c.ratio*float64(len(c.p)) || math.Abs(s.est*float64(len(c.p))/8-float64(n)) > .15*float64(n)+300 {
			t.Errorf("%s: %d bytes of %d, expected %.0f", c.name, n, len(c.p), s.est*float64(len(c.p))/8)
		}
	}
	c := newPackCompressor()
	c.static, c.num = true, true
	for name, p := range map[string][]byte{"text": b5Text(139, 90<<10), "random": genRandomBytes(9, 64<<10), "short": df139Array(1000, 2, 0, false, df139Terrain(1000, 100))} {
		if _, codec := c.encode(p); codec == packCodecNum {
			t.Errorf("%s became a numeric record", name)
		}
	}
	// the same record from any compressor state
	p := df139Array(30000, 2, 1, true, df139Terrain(30000, 1201))
	a, codec := c.encode(p)
	a = slices.Clone(a)
	c.encode(df139Array(9000, 8, 0, false, func(i int) uint64 { return uint64(i * i) }))
	if b, _ := c.encode(p); codec != packCodecNum || !bytes.Equal(a, b) {
		t.Fatalf("codec %d; a second run differs", codec)
	}
	sum := sha256.Sum256(p)
	for _, i := range []int{0, 1, 5, len(a) / 2, len(a) - 1} {
		d := slices.Clone(a)
		d[i] ^= 0x41
		if _, err := decodePackPayload(codec, d, uint32(len(p)), sum, nil); err == nil {
			t.Fatalf("damage at %d not refused", i)
		}
	}
}

func FuzzDF139Decode(f *testing.F) {
	r := rand.New(rand.NewPCG(2, 139))
	for i := range 40 {
		s := nxShape{w: 1 << (i % 4), pred: i % 5, l: 1 + i%7, m: 3, mp: i % 3, dec: 2}
		if s.w < 4 {
			s.mp %= 2
		}
		p := df139Array(300+r.IntN(400), 4, 0, false, func(i int) uint64 { return uint64(i*i) + r.Uint64N(3) })
		f.Add(new(nxEncoder).encode(nil, p, s), uint16(len(p)))
	}
	f.Fuzz(func(t *testing.T, b []byte, n uint16) {
		out := bytes.Repeat([]byte{0xa5}, int(n)+8)
		nxDecode(out[:n:n], b)
		for _, c := range out[n:] {
			if c != 0xa5 {
				t.Fatal("wrote past the end")
			}
		}
	})
}

// TestDF139Lifecycle: maintenance finds that raw packs of numbers are worth coding, writes codec 11 behind its feature, and
// reads, ranges, reopen, verify, damage and repair, repack, tiers and bundles stay exact.
func TestDF139Lifecycle(t *testing.T) {
	g1CDCSpecific(t, "layout") // asserts the physical codec of CDC chunks
	r := rand.New(rand.NewPCG(5, 139))
	walk := 0.0
	objs := map[string][]byte{
		"grid":  df139Array(500000, 2, 0, true, df139Terrain(500000, 1201)),
		"walk":  df139Array(200000, 4, 80, false, func(int) uint64 { walk += r.NormFloat64(); return uint64(math.Float32bits(float32(walk))) }),
		"text":  b5Text(139, 300<<10),
		"noise": genRandomBytes(11, 200<<10),
	}
	dir := t.TempDir()
	s, err := OpenStore(dir)
	mustOK(t, err)
	b5PutAll(t, s, objs)
	smp := newRawSampler(s.packSnap(), nil, 0)
	if !smp.comp.num {
		t.Error("samples do not see numeric records")
	}
	smp.close()
	s.Close()
	b5Repack(t, dir, repackOptions{})
	open := func() {
		t.Helper()
		s, err = OpenStore(dir)
		mustOK(t, err)
		b5CheckAll(t, s, objs)
		if vr, err := s.Verify(true); err != nil || len(vr.Issues) != 0 {
			t.Fatalf("verify -deep: %v %+v", err, vr.Issues)
		}
	}
	open()
	if df23Codecs(s)[packCodecNum] < 5 || !slices.Contains(s.formatSnapshot().Features, packNumFeature) {
		t.Fatalf("codecs %v, features %v", df23Codecs(s), s.formatSnapshot().Features)
	}
	if f := (storeFormat{Features: []string{packNumFeature}}).unknownFeature(); f != "" {
		t.Fatalf("this build does not know %s", f)
	}
	st := s.packSnap()
	var path string
	var e packEntry
	var content []byte
	for sum, loc := range st.primaries() {
		if loc.codec != packCodecNum {
			continue
		}
		data, err := s.casRead(*sum)
		mustOK(t, err)
		if int64(loc.stored) >= packDeflateLen(data) || int64(loc.stored) > packPriceLen(data)*9/8+300 {
			t.Fatalf("a numeric record of %d bytes, DEFLATE %d, priced %d", loc.stored, packDeflateLen(data), packPriceLen(data))
		}
		path, e, content = st.packs[loc.pack].path, st.locEntry(*sum, loc), data
	}
	fb07FlipPackByte(t, path, int64(e.off)+int64(e.stored)/2)
	plan, err := scrubSealedPacks(dir, s.formatSnapshot().StoreFormatVersion, 0, 2, "")
	mustOK(t, err)
	report, err := s.repairScrubReport(t.Context(), plan, func(context.Context, string) ([]byte, error) { return content, nil })
	mustOK(t, err)
	if report.RecordsRepaired != 1 || len(report.Unresolved) != 0 {
		t.Fatalf("repair of a numeric record: %+v", report)
	}
	s.Close()
	open()
	s.Close()
	b5Repack(t, dir, repackOptions{})
	open()
	s.Close()
	if _, err := tierMove(dir, tierMoveOptions{From: tierHot, To: tierCold, All: true, Apply: true}); err != nil {
		t.Fatal(err)
	}
	open()
	// a dense (LZRC) cold tier keeps them: no byte coder comes near
	mustOK(t, s.DeleteObject("b", "noise"))
	delete(objs, "noise")
	s.Close()
	nativeColdLocal = true
	defer func() { nativeColdLocal = false }()
	b5Repack(t, dir, repackOptions{Tier: "cold", Recompress: true})
	open()
	if c := df23Codecs(s); c[packCodecNum] == 0 {
		t.Fatalf("dense cold packs hold codecs %v", c)
	}
	s.Close()
}

// TestDF139CombinedForms: one store holds joint histories (DF138), an edited source (DF136), packs with a constructed
// reference (DF137) and numeric records, some of them in one pack and some the bases of the others. It stays exact over
// reopen, transfer, bundle, retirement of what others rest on, replanning, repack and the cold tier.
func TestDF139CombinedForms(t *testing.T) {
	g1CDCSpecific(t, "layout") // counts the codecs of CDC chunks
	l := newAuthLab(t)
	for i, v := range jhHistory(139, 14, 200<<10) {
		l.put(fmt.Sprintf("rel/%02d", i), v)
	}
	r := rand.New(rand.NewPCG(139, 1))
	grid := df139Array(300000, 2, 0, true, df139Terrain(300000, 1201))
	for i := range 6 { // a grid with later corrections in place, and rows added
		grid = append(bytes.Clone(grid), df139Array(1201*4, 2, 0, true, df139Terrain(1201*4, 1201))...)
		for range 3 {
			grid[r.IntN(len(grid))]++
		}
		l.put(fmt.Sprintf("grid/%d", i), grid)
	}
	src := df133Producers(t)["numpy-pcg64-f8"]
	_, _, all := df133Memory(t, new(src.Source))
	edited := df136Edits["gaps"](all, rand.New(rand.NewPCG(1, 2)))
	resp, err := df133Post(t, l, df136Request(t, "made/gaps", src.Source, edited))
	mustOK(t, err)
	if resp.Stored != "edited" {
		t.Fatalf("the edited source is stored as %s", resp.Stored)
	}
	l.want["made/gaps"] = edited
	pol := defaultServeOptimizePolicy()
	plan := func(stage string) {
		t.Helper()
		if rep := l.optimize(pol); rep.Failed != 0 {
			t.Fatalf("%s: %+v", stage, rep)
		}
		l.reclaim()
		l.offline(func() { b5Repack(t, l.dir, repackOptions{}) })
		l.exact(stage)
		l.verifyOK(stage)
		for k, want := range l.want {
			for _, n := range []int{1, 4 << 10, 100 << 10} {
				a := r.IntN(len(want))
				b := min(len(want)-1, a+n)
				if got := repReadAll(t, l.s, l.man(k), byteRange{int64(a), int64(b)}); !bytes.Equal(got, want[a:b+1]) {
					t.Fatalf("%s: %s [%d,%d] differs", stage, k, a, b)
				}
			}
		}
	}
	plan("planned")
	for k, v := range df137Schemas(139, 40) { // a collection that arrives after the plan is packed as it is
		l.put(k, v)
	}
	l.offline(func() { b5Repack(t, l.dir, repackOptions{}) })
	l.exact("collection packed")
	l.verifyOK("collection packed")
	fs, c := l.s.formatSnapshot().Features, df23Codecs(l.s)
	for _, f := range []string{authJointFeature, sourceFeature, packRef2Feature, packNumFeature} {
		if !slices.Contains(fs, f) {
			t.Errorf("no %s in the store: %v, codecs %v", f, fs, c)
		}
	}
	if len(jhMembers(t, l)) == 0 || c[packCodecNum] == 0 || c[packCodecRel2] == 0 {
		t.Fatalf("%d joint members, codecs %v", len(jhMembers(t, l)), c)
	}
	// a peer that has everything takes the joint and the edited forms as they are; one without gets a refusal
	for k := range l.want {
		rec, err := l.s.authLoad(sha256.Sum256(l.want[k]))
		mustOK(t, err)
		if rec == nil || rec.Form != authFormDelta || k != "made/gaps" && jhMembers(t, l)[k] == nil {
			continue
		}
		caps := l.s.AuthorityCaps()
		caps.Features = slices.DeleteFunc(caps.Features, func(f string) bool { return f == authJointFeature || f == sourceFeature })
		if err := l.s.ExportAuthorityClosureFor(rec.SHA, caps, nil, io.Discard); err == nil {
			t.Fatalf("%s: exported to a peer that cannot read it", k)
		}
		var wire bytes.Buffer
		mustOK(t, l.s.ExportAuthorityClosure(rec.SHA, &wire))
		dst := newAuthLab(t)
		mustOK(t, dst.s.ImportAuthorityClosure(&wire))
		dst.put(k, l.want[k])
		dst.exact("imported " + k)
		dst.verifyOK("imported " + k)
	}
	// the oldest versions go, and with them bases the rest was stated against
	for _, k := range []string{"rel/00", "rel/01", "rel/02", "rel/05", "rel/06", "grid/0", "grid/1", "grid/2"} {
		mustOK(t, l.s.DeleteObject("b", k))
		delete(l.want, k)
	}
	l.s.maintPruneHistory(0)
	plan("retired")
	l.offline(func() {
		if _, err := tierMove(l.dir, tierMoveOptions{From: tierHot, To: tierCold, All: true, Apply: true}); err != nil {
			t.Fatal(err)
		}
		b5Repack(t, l.dir, repackOptions{Tier: "cold"})
	})
	l.exact("cold")
	l.verifyOK("cold")
	if c := df23Codecs(l.s); c[packCodecNum] == 0 {
		t.Fatalf("cold codecs %v", c)
	}
}
