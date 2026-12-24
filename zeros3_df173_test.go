package main

import (
	"bytes"
	"context"
	"encoding/binary"
	"fmt"
	"math"
	"math/rand/v2"
	"slices"
	"strconv"
	"testing"
)

// df173Points is n rows of a lidar-like table of 34 bytes (int32 x, y, z; uint16 intensity; bit fields; class; angle;
// user byte; source id; float64 time; uint16 red, green, blue), after head bytes of something else.
func df173Points(seed uint64, n, head int) []byte {
	r := rand.New(rand.NewPCG(seed, 54))
	p := bytes.Repeat([]byte{0x5a}, head)
	x, y, z := int32(637000), int32(851000), int32(40000)
	t := 2.4e5 + r.Float64()
	red := uint16(20000)
	for range n {
		x += int32(r.IntN(41)) - 20
		y += int32(r.IntN(9)) - 4
		z += int32(r.NormFloat64() * 30)
		t += []float64{1e-5, 1.5e-5, 2e-5}[r.IntN(3)]
		red = uint16(int(red) + r.IntN(512) - 256)
		var row [34]byte
		binary.LittleEndian.PutUint32(row[0:], uint32(x))
		binary.LittleEndian.PutUint32(row[4:], uint32(y))
		binary.LittleEndian.PutUint32(row[8:], uint32(z))
		binary.LittleEndian.PutUint16(row[12:], uint16(100+r.IntN(400)))
		row[14] = byte(0x11 + 0x10*r.IntN(2))
		row[15] = []byte{1, 2, 2, 2, 5, 6}[r.IntN(6)]
		row[16] = byte(int8(r.IntN(30) - 15))
		row[17] = 0
		binary.LittleEndian.PutUint16(row[18:], 7)
		binary.LittleEndian.PutUint64(row[20:], math.Float64bits(t))
		binary.LittleEndian.PutUint16(row[28:], red)
		binary.LittleEndian.PutUint16(row[30:], red-uint16(r.IntN(300)))
		binary.LittleEndian.PutUint16(row[32:], red/2+uint16(r.IntN(100)))
		p = append(p, row[:]...)
	}
	return p
}

// df173Table is n rows of random fields of the given widths, each a column of one kind of bits, big or little endian.
func df173Table(r *rand.Rand, n int, ws []int) []byte {
	type col struct {
		be   bool
		kind int
		v    uint64
	}
	cs := make([]col, len(ws))
	for i := range cs {
		cs[i] = col{r.IntN(2) == 0, r.IntN(6), r.Uint64()}
	}
	var p []byte
	for range n {
		for i, w := range ws {
			c := &cs[i]
			switch c.kind {
			case 0: // a walk
				c.v += uint64(r.IntN(9)) - 4
			case 1: // noise
				c.v = r.Uint64()
			case 2: // constant
			case 3: // odd float bit patterns
				c.v = df139Odd[r.IntN(len(df139Odd))]
			case 4: // floats of a walk
				c.v = math.Float64bits(math.Float64frombits(c.v&0x3fffffffffffffff) + r.NormFloat64())
			default: // a few values
				c.v = uint64(r.IntN(3)) << (8 * uint(r.IntN(w)))
			}
			var b [8]byte
			if c.be {
				binary.BigEndian.PutUint64(b[:], c.v<<(64-8*w))
			} else {
				binary.LittleEndian.PutUint64(b[:], c.v)
			}
			p = append(p, b[:w]...)
		}
	}
	return p
}

func df173Exact(t *testing.T, p, z []byte) {
	t.Helper()
	out := bytes.Repeat([]byte{0xa5}, len(p)+8)
	if !tbDecode(out[:len(p):len(p)], z) || !bytes.Equal(out[:len(p)], p) {
		t.Fatalf("%d bytes do not come back", len(p))
	}
	if !bytes.Equal(out[len(p):], bytes.Repeat([]byte{0xa5}, 8)) {
		t.Fatal("wrote past the end")
	}
}

// TestDF173RowsExact codes tables of every width mix, byte order and kind of bits, with bytes before the first row and after
// the last, whether or not the search would keep the record: a table misread is still the same bytes.
func TestDF173RowsExact(t *testing.T) {
	r := rand.New(rand.NewPCG(1, 54))
	coded := 0
	for iter := range 300 {
		ws := make([]int, 2+r.IntN(10))
		for i := range ws {
			ws[i] = 1 << r.IntN(4)
		}
		head := bytes.Repeat([]byte{byte(iter)}, r.IntN(300))
		p := append(head, df173Table(r, 100+r.IntN(3000), ws)...)
		p = append(p, bytes.Repeat([]byte{0xc3}, r.IntN(50))...)
		if len(p) < nxMinRecord {
			continue
		}
		e := new(rxEncoder)
		rw, start, _, ok := e.plan(p)
		if !ok {
			continue
		}
		z := e.encode([]byte{tbRows}, p, rw, start)
		df173Exact(t, p, z)
		coded++
	}
	if coded < 200 {
		t.Fatalf("only %d of 300 tables found rows", coded)
	}
}

// TestDF173RowsSearch: a table of mixed fields is found and coded far below DEFLATE and a numeric record; arrays of one
// width are left to numeric records; noise and text find nothing.
func TestDF173RowsSearch(t *testing.T) {
	for _, head := range []int{0, 7, 33} {
		p := df173Points(3, 2000, head)
		z := tbRecord(p, len(p))
		if z == nil {
			t.Fatalf("head %d: no row record", head)
		}
		df173Exact(t, p, z)
		nx, nok := nxRecord(nil, p, len(p))
		if d := packDeflateLen(p); int64(len(z)) > d*6/10 || nok && len(z) > len(nx)*95/100 {
			t.Fatalf("head %d: row record %d bytes, DEFLATE %d, numeric %d (%v)", head, len(z), d, len(nx), nok)
		}
		if pr := packPriceLen(p); pr > int64(len(z))*2 || pr < int64(len(z))/2 {
			t.Fatalf("head %d: priced %d for a record of %d", head, pr, len(z))
		}
	}
	grid := df139Array(30000, 2, 0, true, df139Terrain(30000, 1201))
	if _, _, _, ok := new(rxEncoder).plan(grid); ok {
		t.Fatal("an array of one width planned as rows")
	}
	if tbRecord(genRandomBytes(54, 64<<10), 64<<10) != nil {
		t.Fatal("noise coded as a table")
	}
	c := newPackCompressor()
	c.static, c.num, c.tab = true, true, true
	p := df173Points(4, 3000, 5)
	if _, codec := c.encodeAlone(p); codec != packCodecTable {
		t.Fatalf("the pack writer stores codec %d", codec)
	}
	c.tab = false
	if _, codec := c.encodeAlone(p); codec == packCodecTable {
		t.Fatal("table records without tab")
	}
}

func FuzzDF173RowsDecode(f *testing.F) {
	r := rand.New(rand.NewPCG(2, 54))
	for i := range 30 {
		p := df173Table(r, 200+r.IntN(400), []int{1 << (i % 4), 4, 2, 1 << (i % 3), 8})
		e := new(rxEncoder)
		if rw, start, _, ok := e.plan(append(bytes.Repeat([]byte{1}, i), p...)); ok {
			f.Add(e.encode([]byte{tbRows}, p, rw, start), uint16(len(p)))
		}
	}
	f.Add(df173Points(5, 300, 3), uint16(300*34+3))
	f.Fuzz(func(t *testing.T, b []byte, n uint16) {
		out := bytes.Repeat([]byte{0xa5}, int(n)+8)
		tbDecode(out[:n:n], b)
		for _, c := range out[n:] {
			if c != 0xa5 {
				t.Fatal("wrote past the end")
			}
		}
	})
}

// df173Lines is about n lines of a table of the given kind, beginning and ending inside a line.
func df173Lines(seed uint64, kind string, n int) []byte {
	r := rand.New(rand.NewPCG(seed, 173))
	var b bytes.Buffer
	b.WriteString("d of a line\n")
	at := 1700000000
	x, id := 20.0, 100
	names := []string{"north gate", "south gate", "Hall 7", "pier", "roof-2", "old mill"}
	for i := range n {
		at += r.IntN(90)
		x += r.NormFloat64()
		id += r.IntN(3)
		h, m, s := at/3600%24, at/60%60, at%60
		switch kind {
		case "csv":
			fmt.Fprintf(&b, "S%06d,2026-%02d-%02d %02d:%02d:%02d,%.2f,%s,%d\n", id, 1+at/2592000%12, 1+at/86400%28, h, m, s, x, names[r.IntN(6)], r.IntN(1000)-500)
		case "crlf": // quoted cells hold delimiters; empty cells; a comment now and then
			if r.IntN(50) == 0 {
				b.WriteString("# station moved; see log\r\n")
			}
			fmt.Fprintf(&b, "%d;\"%s; %d\";%s;%.3f\r\n", i, names[r.IntN(6)], r.IntN(9), []string{"", "4", "17"}[r.IntN(3)], x*x)
		case "odd": // numbers no printer makes
			fmt.Fprintf(&b, "%s\t%s\t%d\t%s\n", []string{"007", "+1", "-0", "1e5", ".5", "5.", "12", "-3", "99999999999999999999"}[r.IntN(9)],
				strconv.FormatFloat(math.Round(x*4)/4, 'g', -1, 64), r.Int64()>>r.IntN(60), []string{"1.0", "2.5", "3.25", "-1.50", "4"}[r.IntN(5)])
		case "keyed": // long format: a station a line, each close to its last value
			fmt.Fprintf(&b, "%s|%d|%05d|%d\n", names[i%6], i/6, 900+100*(i%6)+r.IntN(4), i%6*7)
		case "json":
			fmt.Fprintf(&b, "{\"id\":\"%d\",\"at\":\"2026-12-%02dT%02d:%02d:%02d.000\",\"place\":\"%s\",\"value\":%.1f,\"ok\":%v}\n", 4000000+i, 1+at/86400%28, h, m, s, names[r.IntN(6)], x, r.IntN(9) > 0)
		case "padded":
			fmt.Fprintf(&b, "ST%05d %8.3f %6d %-12s %4d\n", id, x, r.IntN(100000), names[r.IntN(6)][:4], i%24)
		case "log":
			fmt.Fprintf(&b, "2026-12-24 %02d:%02d:%02d,%03d %s [worker-%d] ", h, m, s, r.IntN(1000), []string{"INFO", "WARN"}[r.IntN(2)], r.IntN(4))
			switch r.IntN(4) {
			case 0:
				fmt.Fprintf(&b, "request %x from 10.0.%d.%d took %d ms\n", r.Uint64(), r.IntN(4), r.IntN(256), r.IntN(900))
			case 1:
				fmt.Fprintf(&b, "block blk_%d stored\n", r.Int64())
			case 2:
				fmt.Fprintf(&b, "retry %d of 5 for %s\n", r.IntN(5), names[r.IntN(6)])
			default:
				b.WriteString("idle\n")
			}
		}
	}
	b.WriteString("the start of")
	return b.Bytes()
}

var df173Kinds = []string{"csv", "crlf", "odd", "keyed", "json", "padded", "log"}

func df173EncodeLines(p []byte) ([]byte, bool) {
	return new(ttEncoder).encode([]byte{tbLines}, p, 2*len(p))
}

// TestDF173LinesExact: tables of every kind, cut anywhere, come back bit for bit.
func TestDF173LinesExact(t *testing.T) {
	r := rand.New(rand.NewPCG(3, 173))
	for _, kind := range df173Kinds {
		coded := 0
		for iter := range 40 {
			p := df173Lines(uint64(iter), kind, 30+r.IntN(3000))
			p = p[r.IntN(100) : len(p)-r.IntN(100)]
			if iter%4 == 0 { // damage, or another table
				for range 1 + r.IntN(30) {
					p[r.IntN(len(p))] = byte(r.Uint32())
				}
			} else if iter%4 == 1 {
				p = append(p, df173Lines(uint64(iter), df173Kinds[r.IntN(len(df173Kinds))], 5)...)
			}
			if z, ok := df173EncodeLines(p); ok {
				df173Exact(t, p, z)
				coded++
			}
		}
		if coded < 25 {
			t.Errorf("%s: only %d of 40 coded", kind, coded)
		}
	}
}

// TestDF173Numbers: whatever a field is read as, it prints as it was: by value for what a printer makes, else as a string.
func TestDF173Numbers(t *testing.T) {
	r := rand.New(rand.NewPCG(4, 173))
	alphabet := []byte("0012345678999-+.. e")
	for iter := range 3000 {
		n := 16 + r.IntN(200)
		var p []byte
		for range n {
			switch iter % 3 {
			case 0:
				for range r.IntN(20) {
					p = append(p, alphabet[r.IntN(len(alphabet))])
				}
			case 1:
				p = strconv.AppendFloat(p, float64(r.IntN(100000)-50000)/[]float64{1, 10, 100, 1000}[r.IntN(4)], 'f', []int{-1, 1, 2, 3}[iter%4], 64)
			default:
				p = fmt.Appendf(p, []string{"%d", "%05d", "%6d", "%19d", "%018d"}[iter%5], r.Int64()>>(4+r.IntN(60)))
			}
			p = append(p, ',', byte('a'+r.IntN(3)), '\n')
		}
		if z, ok := df173EncodeLines(p); ok {
			df173Exact(t, p, z)
		}
	}
}

// TestDF173LinesSearch: tables of lines are found and coded well below the other codecs; prose and code are not worse off.
func TestDF173LinesSearch(t *testing.T) {
	c := newPackCompressor()
	c.static, c.num = true, true
	for kind, most := range map[string]float64{"csv": 0.75, "crlf": 0.8, "odd": 1, "keyed": 0.45, "json": 0.8, "padded": 0.9, "log": 0.9} {
		p := df173Lines(9, kind, 2500)
		c.tab = false
		old, _ := c.encodeAlone(p)
		n := len(old)
		c.tab = true
		z, codec := c.encodeAlone(p)
		if codec != packCodecTable || float64(len(z)) > most*float64(n) {
			t.Errorf("%s: codec %d, %d bytes of %d, %d without tables", kind, codec, len(z), len(p), n)
		}
		if z := bytes.Clone(z); codec == packCodecTable {
			df173Exact(t, p, z)
			if pr := packPriceLen(p); pr != int64(len(z)) {
				t.Errorf("%s: priced %d, stored %d", kind, pr, len(z))
			}
		}
	}
}

func FuzzDF173LinesExact(f *testing.F) {
	for i, k := range df173Kinds {
		f.Add(df173Lines(uint64(i), k, 40))
	}
	f.Fuzz(func(t *testing.T, p []byte) {
		if z, ok := df173EncodeLines(p); ok {
			df173Exact(t, p, z)
		}
	})
}

func FuzzDF173LinesDecode(f *testing.F) {
	for i, k := range df173Kinds {
		p := df173Lines(uint64(i), k, 120)
		if z, ok := df173EncodeLines(p); ok {
			f.Add(z, uint16(len(p)))
		}
	}
	f.Fuzz(func(t *testing.T, b []byte, n uint16) {
		out := bytes.Repeat([]byte{0xa5}, int(n)+8)
		tbDecode(out[:n:n], b)
		for _, c := range out[n:] {
			if c != 0xa5 {
				t.Fatal("wrote past the end")
			}
		}
	})
}

// TestDF173LinesDamage: a changed or cut record is refused or gives other bytes within bounds, never a crash; its digest
// tells the rest.
func TestDF173LinesDamage(t *testing.T) {
	r := rand.New(rand.NewPCG(5, 173))
	for i, k := range df173Kinds {
		p := df173Lines(uint64(i), k, 400)
		z, ok := df173EncodeLines(p)
		if !ok {
			t.Fatal(k)
		}
		out := make([]byte, len(p))
		for range 3000 {
			b := bytes.Clone(z)
			switch r.IntN(3) {
			case 0:
				b = b[:r.IntN(len(b))]
				if tbDecode(out, b) {
					t.Fatalf("%s: a cut record decodes", k)
				}
			default:
				for range 1 + r.IntN(3) {
					b[r.IntN(len(b))] = byte(r.Uint32())
				}
				tbDecode(out, b)
			}
		}
		for _, n := range []int{0, 1, len(p) - 1, len(p) + 1} {
			if tbDecode(make([]byte, n), z) {
				t.Fatalf("%s: decodes to %d bytes", k, n)
			}
		}
		df173Exact(t, p, z)
	}
}

// TestDF173Cache: a record made for its price is the one the pack writer stores, also when many writers ask at once and
// after others pushed it out; the cache keeps within its bytes.
func TestDF173Cache(t *testing.T) {
	p := df173Lines(20, "csv", 2000)
	want, ok := df173EncodeLines(p)
	if !ok {
		t.Fatal("not coded")
	}
	done := make(chan bool)
	for i := range 8 {
		go func() {
			ok := true
			for j := range 40 {
				q := df173Points(uint64(100*i+j), 200, i)
				df173Exact(t, q, tbRecord(q, len(q)))
				ok = ok && bytes.Equal(tbRecord(p, len(p)), want)
			}
			done <- ok
		}()
	}
	for range 8 {
		if !<-done {
			t.Fatal("other bytes")
		}
	}
	var c tbCache
	for i := range 3000 {
		var sum [32]byte
		binary.LittleEndian.PutUint32(sum[:], uint32(i))
		c.put(sum, make([]byte, 10000))
		c.put(sum, make([]byte, 10000))
	}
	if c.bytes > tbMadeBytes || len(c.m) != len(c.order) || len(c.m) != c.bytes/(10000+tbMadeCost) {
		t.Fatalf("%d bytes, %d records, %d in order", c.bytes, len(c.m), len(c.order))
	}
}

// TestDF173Lifecycle: maintenance codes packs of tables as table records behind their feature, and reads, reopen, verify,
// damage and repair, repack, tiers and the dense cold tier stay exact.
func TestDF173Lifecycle(t *testing.T) {
	g1CDCSpecific(t, "layout") // asserts the physical codec of CDC chunks
	objs := map[string][]byte{
		"points": df173Points(6, 40000, 227),
		"more":   df173Points(7, 20000, 0),
		"csv":    df173Lines(30, "csv", 12000),
		"log":    df173Lines(31, "log", 9000),
		"grid":   df139Array(200000, 2, 0, true, df139Terrain(200000, 1201)),
		"text":   b5Text(154, 200<<10),
		"noise":  genRandomBytes(54, 200<<10),
	}
	dir := t.TempDir()
	s, err := OpenStore(dir)
	mustOK(t, err)
	b5PutAll(t, s, objs)
	smp := newRawSampler(s.packSnap(), nil, 0)
	if !smp.comp.tab {
		t.Error("samples do not see table records")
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
	if c := df23Codecs(s); c[packCodecTable] < 10 || c[packCodecNum] == 0 || !slices.Contains(s.formatSnapshot().Features, packTableFeature) {
		t.Fatalf("codecs %v, features %v", c, s.formatSnapshot().Features)
	}
	if f := (storeFormat{Features: []string{packTableFeature}}).unknownFeature(); f != "" {
		t.Fatalf("this build does not know %s", f)
	}
	st := s.packSnap()
	var path string
	var e packEntry
	var content []byte
	for sum, loc := range st.primaries() {
		if loc.codec != packCodecTable {
			continue
		}
		data, err := s.casRead(*sum)
		mustOK(t, err)
		if int64(loc.stored) >= packDeflateLen(data) || int64(loc.stored) > packPriceLen(data)*3/2+300 {
			t.Fatalf("a table record of %d bytes, DEFLATE %d, priced %d", loc.stored, packDeflateLen(data), packPriceLen(data))
		}
		path, e, content = st.packs[loc.pack].path, st.locEntry(*sum, loc), data
	}
	fb07FlipPackByte(t, path, int64(e.off)+int64(e.stored)/2)
	plan, err := scrubSealedPacks(dir, s.formatSnapshot().StoreFormatVersion, 0, 2, "")
	mustOK(t, err)
	report, err := s.repairScrubReport(t.Context(), plan, func(context.Context, string) ([]byte, error) { return content, nil })
	mustOK(t, err)
	if report.RecordsRepaired != 1 || len(report.Unresolved) != 0 {
		t.Fatalf("repair of a table record: %+v", report)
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
	mustOK(t, s.DeleteObject("b", "noise"))
	delete(objs, "noise")
	s.Close()
	nativeColdLocal = true
	defer func() { nativeColdLocal = false }()
	b5Repack(t, dir, repackOptions{Tier: "cold", Recompress: true})
	open()
	if c := df23Codecs(s); c[packCodecTable] == 0 {
		t.Fatalf("dense cold packs hold codecs %v", c)
	}
	s.Close()
	// without table records the store stays readable and a rewrite codes the tables otherwise
	packTables = false
	defer func() { packTables = true }()
	b5Repack(t, dir, repackOptions{Tier: "cold", Recompress: true})
	open()
	if c := df23Codecs(s); c[packCodecTable] != 0 {
		t.Fatalf("rewritten without table records, codecs %v", c)
	}
	s.Close()
}

// TestDF173OldPacks: packs a build without table records coded are coded again by repack -recompress, once, and by nothing
// that leaves them as they are.
func TestDF173OldPacks(t *testing.T) {
	g1CDCSpecific(t, "layout") // asserts the physical codec of CDC chunks
	objs := map[string][]byte{"csv": df173Lines(40, "csv", 20000), "points": df173Points(41, 20000, 0), "text": b5Text(173, 300<<10)}
	dir := t.TempDir()
	s, err := OpenStore(dir)
	mustOK(t, err)
	b5PutAll(t, s, objs)
	s.Close()
	packTables = false
	defer func() { packTables = true }()
	b5Repack(t, dir, repackOptions{Recompress: true})
	packTables = true
	count := func() (n int) {
		t.Helper()
		s, err := OpenStore(dir)
		mustOK(t, err)
		defer s.Close()
		b5CheckAll(t, s, objs)
		if vr, err := s.Verify(true); err != nil || len(vr.Issues) != 0 {
			t.Fatalf("verify -deep: %v %+v", err, vr.Issues)
		}
		return df23Codecs(s)[packCodecTable]
	}
	if n := count(); n != 0 {
		t.Fatalf("%d table records without tables", n)
	}
	repack := func(opt repackOptions) RepackResult {
		t.Helper()
		opt.Compress, opt.TargetBytes, opt.MaxLivePercent, opt.RawMinBenefit = true, 64<<20, 50, archiveMinBenefit
		res, err := repackStore(dir, opt)
		mustOK(t, err)
		return res
	}
	if res := repack(repackOptions{}); res.TableSelected != 0 || count() != 0 {
		t.Fatalf("an ordinary repack codes old packs again: %+v", res)
	}
	if res := repack(repackOptions{Recompress: true}); res.PacksRewritten == 0 || count() < 5 {
		t.Fatalf("old packs stay: %+v", res)
	}
	if res := repack(repackOptions{Recompress: true}); res.TableSelected != 0 {
		t.Fatalf("coded again: %+v", res)
	}
}
