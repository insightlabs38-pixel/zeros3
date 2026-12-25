package main

// DF193: code records (section 4b7).

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"math/bits"
	"math/rand/v2"
	"os"
	"slices"
	"testing"
)

// df193X86 makes n bytes or a little more of what a compiler emits for x86-64: functions with calls, addresses and frames.
func df193X86(seed uint64, n int) []byte {
	r := rand.New(rand.NewPCG(seed, 193))
	u32 := func(b []byte, v int) []byte { return binary.LittleEndian.AppendUint32(b, uint32(v)) }
	var b []byte
	for len(b) < n {
		if r.IntN(24) == 0 {
			b = append(b, "\x48\x83\xc4\x28\x5b\x5d\xc3\x66\x2e\x0f\x1f\x84\x00\x00\x00\x00\x00\x55\x48\x89\xe5\x53\x48\x83\xec\x28"...)
		}
		reg := byte(r.IntN(4))
		switch r.IntN(14) {
		case 0, 1:
			b = append(b, 0x48, 0x8b, 0x44|reg<<3, 0x24, byte(r.IntN(8)*8))
		case 2:
			b = append(b, 0x48, 0x89, 0x45|reg<<3, -byte(r.IntN(8)*8))
		case 3, 4:
			b = u32(append(b, 0xe8), r.IntN(60)*4096-len(b)-5)
		case 5:
			b = u32(append(b, 0x48, 0x8d, 0x05|reg<<3), 1<<20+r.IntN(90)*48-len(b)-7)
		case 6:
			b = append(b, 0x48, 0x85, 0xc0, 0x74, byte(r.IntN(100)))
		case 7:
			b = u32(append(b, 0x0f, 0x84+byte(r.IntN(2))), r.IntN(3000)-800)
		case 8:
			b = u32(append(b, 0x41, 0xb8|reg), r.IntN(40))
		case 9:
			b = u32(append(b, 0x4c, 0x8b, 0x80|reg<<3|7), 0x100+8*r.IntN(20))
		case 10:
			b = append(b, 0xf2, 0x0f, 0x10, 0x04|reg<<3, 0xc8|reg)
		case 11:
			b = append(b, 0xc5, 0xfd, 0x6f, 0x46|reg<<3, 0x20)
		case 12:
			b = append(b, 0x48, 0x31, 0xc0|reg<<3|reg, 0x48, 0x01, 0xc8)
		case 13:
			b = append(b, 0x66, 0x81, 0x3f, byte(r.IntN(9)), 0, 0x48, 0xb8, 1, 2, 3, byte(r.IntN(256)), 5, 6, 7, 8)
		}
	}
	return b
}

// df193A64 is the same for AArch64.
func df193A64(seed uint64, n int) []byte {
	r := rand.New(rand.NewPCG(seed, 194))
	var b []byte
	for len(b) < n {
		pc, reg, off := len(b)/4, uint32(r.IntN(9)), uint32(r.IntN(16))
		w := []uint32{
			0xf9400000 | off<<10 | 31<<5 | reg, 0xf9000000 | off<<10 | 19<<5 | reg, 0xaa0003e0 | reg<<16 | reg>>1,
			0x94000000 | uint32(r.IntN(70)*512-pc)&0x3ffffff, 0x90000000 | uint32(300+r.IntN(9)-pc>>10)<<5&0xffffe0 | reg,
			0x91000000 | off<<14 | reg<<5 | reg, 0xb4000000 | off<<7 | reg, 0x54000001 | off<<8, 0xa9410000 | off<<15 | 31<<5 | reg, 0xd65f03c0,
			0x94000000 | uint32(r.IntN(70)*512-pc)&0x3ffffff, 0x52800000 | off<<5 | reg, 0xf100001f | reg<<5 | off<<10,
		}[r.IntN(13)]
		b = binary.LittleEndian.AppendUint32(b, w)
	}
	return b
}

func df193Exact(t testing.TB, p []byte, form byte, runs []int) int {
	t.Helper()
	e := mcEncoders.Get().(*mcEncoder)
	defer mcEncoders.Put(e)
	e.runs = append(e.runs[:0], runs...)
	z := e.encode([]byte("ab"), p, form)[2:]
	out := bytes.Repeat([]byte{0xa5}, len(p)+40)
	if !mcDecode(out[:len(p):len(p)], z) || !bytes.Equal(out[:len(p)], p) {
		t.Fatalf("form %d of %d bytes comes back wrong", form, len(p))
	}
	if !bytes.Equal(out[len(p):], bytes.Repeat([]byte{0xa5}, 40)) {
		t.Fatal("written past the record")
	}
	return len(z)
}

// df193Runs cuts n bytes into at most k runs.
func df193Runs(r *rand.Rand, n, k int) []int {
	var v []int
	for range r.IntN(k) {
		v = append(v, r.IntN(n+1))
	}
	v = append(v, n)
	slices.Sort(v)
	return v
}

// TestDF193Exact: whatever the bytes, the form and the runs, a record gives back the same bytes.
func TestDF193Exact(t *testing.T) {
	r := rand.New(rand.NewPCG(1, 193))
	in := [][]byte{df193X86(1, 60000), df193A64(2, 60000), genRandomBytes(193, 30000), b5Text(193, 30000), make([]byte, 9000), bytes.Repeat([]byte{0xe8}, 9000)}
	if exe, err := os.Executable(); err == nil { // this program, whatever it is made for
		if b, err := os.ReadFile(exe); err == nil && len(b) > 1<<20 {
			in = append(in, b[len(b)/3:][:150000], b[len(b)/2:][:90001])
		}
	}
	for _, p := range in {
		for form := range byte(5) {
			df193Exact(t, p, form, []int{0, len(p)})
			q := p[r.IntN(100):][:r.IntN(5000)+100]
			df193Exact(t, q, form, df193Runs(r, len(q), 6))
		}
	}
	for n := range 80 { // around the margin, and nothing at all
		df193Exact(t, df193X86(uint64(n), 100)[:n], mcX86, []int{0, n})
		if n >= 4 {
			df193Exact(t, df193A64(uint64(n), 100)[:n], byte(n&3), nil)
		}
	}
}

// TestDF193Instructions: every opcode of every map with every ModRM and with prefixes, each in a record that goes on with code, so
// that the encoder's reading of lengths and the decoder's are the same.
func TestDF193Instructions(t *testing.T) {
	r := rand.New(rand.NewPCG(2, 193))
	tail := df193X86(3, 64)
	lead := [][]byte{{}, {0x66}, {0x48}, {0x66, 0x48}, {0xf2, 0x41}, {0x2e, 0x66, 0xf0, 0x65}, {0x66, 0x66, 0x66, 0x66, 0x66}, {0x66, 0x66, 0x66, 0x66, 0x4f}}
	maps := [][]byte{{}, {0x0f}, {0x0f, 0x38}, {0x0f, 0x3a}, {0xc5, 0xf9}, {0xc4, 0xe1, 0x7d}, {0xc4, 0xe2, 0x7d}, {0xc4, 0xe3, 0x7d}, {0xc4, 0, 0}, {0x62, 0xf1, 0x7c, 0x48}, {0x62, 0xf3, 0xfd, 0x48}, {0x62, 0xf6, 0, 0}}
	for _, m := range maps {
		var p []byte
		for _, l := range lead {
			for op := range 256 {
				for range 6 {
					p = append(append(append(p, l...), m...), byte(op), byte(r.Uint32()), byte(r.Uint32()))
					p = binary.LittleEndian.AppendUint64(p, r.Uint64())[:len(p)+r.IntN(9)]
				}
			}
		}
		for mod := range 256 {
			p = append(append(append(p, m...), 0x8b, byte(mod), byte(r.Uint32())), tail[:r.IntN(12)]...)
			p = append(append(append(p, m...), 0xf7, byte(mod), byte(r.Uint32())), tail[:r.IntN(12)]...)
		}
		df193Exact(t, append(p, tail...), mcX86, []int{0, len(p) + len(tail)})
	}
}

// TestDF193Find: code is found wherever a record begins and beside data, coded well below any other record, and not found in
// anything else.
func TestDF193Find(t *testing.T) {
	c := newPackCompressor()
	c.static, c.num, c.tab = true, true, true
	alone := func(p []byte, code bool) (int, byte) {
		c.code = code
		z, codec := c.encodeAlone(p)
		if codec == packCodecCode {
			out := make([]byte, len(p))
			if !mcDecode(out, z) || !bytes.Equal(out, p) {
				t.Fatal("wrong bytes")
			}
		}
		return len(z), codec
	}
	x, a := df193X86(5, 90000), df193A64(6, 90000)
	text := b5Text(5, 60000)
	for _, v := range []struct {
		name string
		p    []byte
		most float64
	}{
		{"x86-64", x[3:], .9}, {"AArch64", a, .95}, {"AArch64 at 1", a[1:], .95}, {"AArch64 at 2", a[2:], .95}, {"AArch64 at 3", a[3:], .95},
		{"code behind text", slices.Concat(text[:30000], x[:40000]), .94}, {"code between noise", slices.Concat(genRandomBytes(1, 20000), x[:50000], genRandomBytes(2, 9000)), .97},
	} {
		n, codec := alone(v.p, true)
		m, other := alone(v.p, false)
		if codec != packCodecCode || float64(n) > v.most*float64(m) {
			t.Errorf("%s: %d bytes in codec %d, %d in codec %d without code records", v.name, n, codec, m, other)
		}
	}
	digits := make([]byte, 60000) // UTF-16: every second byte could be the highest of a word
	for i := 1; i < len(digits); i += 2 {
		digits[i] = '4' + byte(i*i%31%6)
	}
	for name, p := range map[string][]byte{
		"digits": digits, "text": text, "noise": genRandomBytes(7, 60000), "zeros": make([]byte, 60000), "csv": df173Lines(3, "csv", 1500), "log": df173Lines(4, "log", 900),
		"points": df173Points(5, 2000, 3), "grid": df139Array(30000, 2, 0, true, df139Terrain(30000, 1201)), "short": x[:mcMinRecord],
	} {
		if z, sure := mcRecord(nil, p); z != nil || sure || mcSure(p) {
			t.Errorf("code found in %s", name)
		}
	}
	if !mcSure(x) || !mcSure(a) {
		t.Error("not sure of plain code")
	}
	if n, d := packPriceLen(x), packDeflateLen(x); n >= scPrice(d) || n < d/2 {
		t.Errorf("code that DEFLATE takes to %d bytes is priced %d", d, n)
	}
}

// TestDF193Tables: a decoding table built by doubling is the one that sets every entry of every code by itself, and the same
// codes are refused.
func TestDF193Tables(t *testing.T) {
	r := rand.New(rand.NewPCG(5, 193))
	var hs pdHuffScratch
	valid := 0
	for i := range 6000 {
		l, hb := make([]uint8, 2+r.IntN(255)), uint(scBits)
		if i%3 == 0 { // lengths that seldom make a code, or a single symbol
			for range r.IntN(3) + 1 {
				l[r.IntN(len(l))] = uint8(r.IntN(3))
			}
		} else {
			f := make([]int32, len(l))
			for j := range f {
				f[j] = int32(r.ExpFloat64() * float64(r.IntN(1<<r.IntN(12))))
			}
			scHuffLens(f, scBits-i%3, l, &hs)
		}
		if i%5 == 0 {
			hb = scLenBits
		}
		got, want := make([]uint16, 1<<hb), make([]uint16, 1<<hb)
		for j := range got {
			got[j] = 0xffff
		}
		ok := scTable(got, l, hb)
		sum, top, used, code := 0, uint(0), 0, 0
		for n := uint(1); n < 16; n++ { // canonical codes, by length and symbol
			code <<= 1
			for s, x := range l {
				if uint(x) != n {
					continue
				}
				sum += 1 << (15 - n)
				top = n
				used++
				for j := range want {
					if n <= hb && bits.Reverse16(uint16(j))>>(16-n) == uint16(code) {
						want[j] = uint16(s)<<8 | uint16(n)
					}
				}
				code++
			}
		}
		if ok != (top <= hb && (sum == 1<<15 || used == 1 && top == 1)) || ok && !slices.Equal(got, want) {
			t.Fatalf("%d: %v for lengths %v", i, ok, l)
		}
		if ok {
			valid++
		}
	}
	if valid < 1000 || valid > 5500 {
		t.Fatalf("%d valid codes", valid)
	}
}

// TestDF193Golden: records written once decode for ever.
func TestDF193Golden(t *testing.T) {
	for _, v := range []struct{ file, sum string }{
		{"x86", "f196ee85b8e90103"}, {"a64", "d7cad61ffd6809bc"},
	} {
		z, err := os.ReadFile("testdata/df193/" + v.file + ".rec")
		mustOK(t, err)
		n := binary.LittleEndian.Uint32(z)
		out := make([]byte, n)
		if !mcDecode(out, z[4:]) {
			t.Fatalf("%s does not decode", v.file)
		}
		if sum := sha256.Sum256(out); hex.EncodeToString(sum[:8]) != v.sum {
			t.Fatalf("%s decodes to other bytes", v.file)
		}
	}
}

// TestDF193Damage: no damaged or cut record writes outside its output, panics, or decodes from less than all of its bytes.
func TestDF193Damage(t *testing.T) {
	r := rand.New(rand.NewPCG(4, 193))
	for _, p := range [][]byte{df193X86(7, 6000), df193A64(8, 6000)} {
		z, _ := mcRecord(nil, p)
		out := make([]byte, len(p), len(p)+64)
		for i := range z {
			if mcDecode(out, z[:i]) {
				t.Fatalf("the first %d of %d bytes decode", i, len(z))
			}
		}
		if mcDecode(out, append(bytes.Clone(z), 0)) || mcDecode(out[:len(p)-1], z) || mcDecode(append(out, 0), z) {
			t.Fatal("a record of another length decodes")
		}
		for range 6000 {
			q := bytes.Clone(z)
			for range 1 + r.IntN(3) {
				q[r.IntN(len(q))] ^= 1 << r.IntN(8)
			}
			mcDecode(out, q)
		}
	}
}

// TestDF193Columns: a record whose columns hold as many bytes as its output, but not those its instructions take, is refused.
func TestDF193Columns(t *testing.T) {
	p := df193X86(11, 5000)
	e := new(mcEncoder)
	make1 := func(change func(c *[mcCols][]byte)) []byte {
		e.s.split(p, []int{0, len(p)})
		change(&e.s.col)
		z := binary.AppendUvarint([]byte{mcX86, 2, 0}, uint64(len(p)))
		return bytes.Clone(e.fields(z))
	}
	out := make([]byte, len(p))
	if !mcDecode(out, make1(func(*[mcCols][]byte) {})) || !bytes.Equal(out, p) {
		t.Fatal("the record itself")
	}
	move := func(from, to, n int) func(c *[mcCols][]byte) {
		return func(c *[mcCols][]byte) {
			k := len(c[from]) - n
			c[to] = append(c[to], c[from][k:]...)
			c[from] = c[from][:k]
		}
	}
	for from := range mcCols {
		for to := range mcCols {
			n := 1
			if from >= mcWide && from <= mcImm32 || to >= mcWide && to <= mcImm32 {
				n = 4
			}
			if from != to && mcDecode(out, make1(move(from, to, n))) {
				t.Errorf("%d bytes of column %d in column %d decode", n, from, to)
			}
		}
	}
}

func FuzzDF193Decode(f *testing.F) {
	for i := range uint64(6) {
		for _, p := range [][]byte{df193X86(i, 4200), df193A64(i, 4200), slices.Concat(b5Text(i, 3000), df193X86(i, 5000))} {
			z, _ := mcRecord(nil, p)
			f.Add(z, uint16(len(p)))
		}
	}
	f.Fuzz(func(t *testing.T, z []byte, n uint16) {
		mcDecode(make([]byte, n), z)
	})
}

func FuzzDF193Exact(f *testing.F) {
	f.Add(df193X86(1, 3000), byte(4), uint16(100), uint16(2000))
	f.Add(df193A64(1, 3000), byte(1), uint16(0), uint16(0))
	f.Fuzz(func(t *testing.T, p []byte, form byte, a, b uint16) {
		if form %= 5; form < mcX86 && len(p) < 4 {
			return
		}
		x, y := min(int(a), len(p)), min(int(b), len(p))
		df193Exact(t, p, form, []int{min(x, y), max(x, y), len(p)})
	})
}

// TestDF193Lifecycle: packs of code become code records behind their feature, and reads, reopen, verify, damage and repair,
// repack, tiers, the dense cold tier and a build without them stay exact; repack -recompress codes older packs again, once.
func TestDF193Lifecycle(t *testing.T) {
	g1CDCSpecific(t, "layout") // asserts the physical codec of CDC chunks
	objs := map[string][]byte{
		"x86": df193X86(20, 900<<10), "a64": df193A64(21, 700<<10), "mixed": slices.Concat(b5Text(3, 100<<10), df193X86(22, 200<<10), genRandomBytes(5, 90<<10)),
		"text": b5Text(193, 200<<10), "noise": genRandomBytes(54, 200<<10),
	}
	dir := t.TempDir()
	s, err := OpenStore(dir)
	mustOK(t, err)
	b5PutAll(t, s, objs)
	s.Close()
	count := func() int {
		t.Helper()
		s, err = OpenStore(dir)
		mustOK(t, err)
		defer s.Close()
		b5CheckAll(t, s, objs)
		if vr, err := s.Verify(true); err != nil || len(vr.Issues) != 0 {
			t.Fatalf("verify -deep: %v %+v", err, vr.Issues)
		}
		return df23Codecs(s)[packCodecCode]
	}
	repack := func(opt repackOptions) RepackResult {
		t.Helper()
		opt.Compress, opt.TargetBytes, opt.MaxLivePercent, opt.RawMinBenefit = true, 64<<20, 50, archiveMinBenefit
		res, err := repackStore(dir, opt)
		mustOK(t, err)
		return res
	}
	packCode = false
	defer func() { packCode = true }()
	b5Repack(t, dir, repackOptions{})
	if n := count(); n != 0 || slices.Contains(s.formatSnapshot().Features, packCodeFeature) {
		t.Fatalf("%d code records without code", n)
	}
	packCode = true
	if repack(repackOptions{}); count() != 0 {
		t.Fatal("an ordinary repack codes old packs again")
	}
	if res := repack(repackOptions{Recompress: true}); res.PacksRewritten == 0 || count() < 15 {
		t.Fatalf("old packs stay: %+v", res)
	}
	if res := repack(repackOptions{Recompress: true}); res.TableSelected != 0 {
		t.Fatalf("coded again: %+v", res)
	}
	if !slices.Contains(s.formatSnapshot().Features, packCodeFeature) || (storeFormat{Features: []string{packCodeFeature}}).unknownFeature() != "" {
		t.Fatalf("features %v", s.formatSnapshot().Features)
	}

	s, err = OpenStore(dir)
	mustOK(t, err)
	st := s.packSnap()
	var path string
	var e packEntry
	var content []byte
	for sum, loc := range st.primaries() {
		if loc.codec == packCodecCode {
			content, err = s.casRead(*sum)
			mustOK(t, err)
			path, e = st.packs[loc.pack].path, st.locEntry(*sum, loc)
		}
	}
	fb07FlipPackByte(t, path, int64(e.off)+int64(e.stored)/2)
	plan, err := scrubSealedPacks(dir, s.formatSnapshot().StoreFormatVersion, 0, 2, "")
	mustOK(t, err)
	report, err := s.repairScrubReport(t.Context(), plan, func(context.Context, string) ([]byte, error) { return content, nil })
	mustOK(t, err)
	if report.RecordsRepaired != 1 || len(report.Unresolved) != 0 {
		t.Fatalf("repair of a code record: %+v", report)
	}
	s.Close()
	count()

	if _, err := tierMove(dir, tierMoveOptions{From: tierHot, To: tierCold, All: true, Apply: true}); err != nil {
		t.Fatal(err)
	}
	if count() < 15 {
		t.Fatal("a tier move codes records again")
	}
	s, err = OpenStore(dir)
	mustOK(t, err)
	mustOK(t, s.DeleteObject("b", "noise"))
	delete(objs, "noise")
	s.Close()
	nativeColdLocal = true
	defer func() { nativeColdLocal = false }()
	b5Repack(t, dir, repackOptions{Tier: "cold", Recompress: true})
	dense := count()
	t.Logf("a dense cold tier holds %d code records", dense)
	packCode = false
	b5Repack(t, dir, repackOptions{Tier: "cold", Recompress: true})
	if n := count(); n != 0 {
		t.Fatalf("%d code records rewritten without code", n)
	}
}

// TestDF193OldPacks: a pack in which every record is coded already, by a build without code records, is found by a sample.
func TestDF193OldPacks(t *testing.T) {
	g1CDCSpecific(t, "layout") // asserts the physical codec of CDC chunks
	objs := map[string][]byte{"x86": df193X86(30, 700<<10)}
	dir := t.TempDir()
	s, err := OpenStore(dir)
	mustOK(t, err)
	b5PutAll(t, s, objs)
	s.Close()
	packCode = false
	defer func() { packCode = true }()
	b5Repack(t, dir, repackOptions{Recompress: true})
	packCode = true
	selected := func() int { // by the sample alone: other rules take a pack for a raw manifest in it
		t.Helper()
		s, err := OpenStore(dir)
		mustOK(t, err)
		defer s.Close()
		b5CheckAll(t, s, objs)
		rr, err := s.reachabilityScan(false, nil)
		mustOK(t, err)
		var res RepackResult
		return len(s.selectTableGain(s.packUsagesLive(rr.liveSet()), nil, rr.liveSet(), archiveMinBenefit, &res))
	}
	if n := selected(); n != 1 {
		t.Fatalf("%d packs of static code selected", n)
	}
	b5Repack(t, dir, repackOptions{Recompress: true})
	if n := selected(); n != 0 {
		t.Fatalf("%d packs of code records selected", n)
	}
}
