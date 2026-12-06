package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"math/rand"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
)

type shape115 struct {
	f    *repCLFile
	h    *repCLHeapView
	c    *repCLCtx
	d    []byte
	p    []repCLbodyGeom
	pm   repCLposMap
	plen int
}

func files115(t testing.TB) []string {
	t.Helper()
	var out []string
	for _, p := range strings.Split(os.Getenv("MA115_DLL"), ":") {
		if p == "" {
			continue
		}
		m, e := filepath.Glob(p)
		if e != nil {
			t.Fatal(e)
		}
		out = append(out, m...)
	}
	if len(out) == 0 {
		t.Skip("set MA115_DLL")
	}
	slices.Sort(out)
	return out
}
func fname115(s string) string {
	if filepath.Base(s) == "raw" {
		s = filepath.Dir(s)
	}
	return strings.TrimSuffix(filepath.Base(s), ".dll")
}
func ctx115(f *repCLFile, d []byte) (*repCLCtx, error) {
	s := &repCLclrSource{r: bytes.NewReader(d), size: int64(len(d)), lo: -1}
	c, e := repCLnewCtxAt(f, s, 3)
	if e == nil {
		c.Marks = repCLderiveMarksAt(c)
		e = c.err
		if e == nil {
			e = c.BuildOwners()
		}
	}
	return c, e
}
func load115(t testing.TB, file string) shape115 {
	t.Helper()
	d, e := os.ReadFile(file)
	if e != nil {
		t.Fatal(e)
	}
	f, e := repCLParse(bytes.NewReader(d), int64(len(d)), repCLLimits{})
	if e != nil {
		t.Fatal(file, e)
	}
	c, e := ctx115(f, d)
	if e != nil {
		t.Fatal(file, e)
	}
	s := &repCLclrSource{r: bytes.NewReader(d), size: int64(len(d)), lo: -1}
	b, e := repCLcompactFindBodiesAt(f, s, false)
	if e != nil {
		t.Fatal(file, e)
	}
	repCLvalidateBodiesAt(f, s, c.HV, b)
	var q []repCLbodyGeom
	for _, v := range b {
		q = append(q, repCLbodyGeom{Row: v.Row, Off: v.Body.Off, End: v.Body.End, Opaque: v.Opaque})
	}
	n := len(d)
	for _, x := range f.Excised {
		n -= int(x.Len)
	}
	return shape115{f, c.HV, c, d, q, repCLposMap{f.Excised}, n}
}
func stats115(t *testing.T, name string, a, b []repIXSec) {
	t.Helper()
	if !reflect.DeepEqual(a, b) {
		for j := 0; j < min(len(a), len(b)); j++ {
			if !reflect.DeepEqual(a[j], b[j]) {
				x, y := a[j], b[j]
				t.Fatalf("%s section %d old=%d/%d/%d items=%d new=%d/%d/%d items=%d", name, j, x.Type, x.Off, x.End, len(x.Items), y.Type, y.Off, y.End, len(y.Items))
			}
		}
		t.Fatal(name, "section count", len(a), len(b))
	}
}
func compareSections115(t *testing.T, label string, f *repCLFile, d []byte, h *repCLHeapView, p []repCLbodyGeom, pm repCLposMap, plen int) int {
	t.Helper()
	a := secs115Reference(f, d, h, p, pm, plen)
	b := repCLbuildSecsAt(f, d, h, p, pm, plen)
	stats115(t, label, a, b)
	var n int
	for _, s := range b {
		n += len(s.Items)
	}
	return n
}
func TestMA115RealSections(t *testing.T) {
	var cells, items int
	for _, f := range files115(t) {
		x := load115(t, f)
		items += compareSections115(t, f, x.f, x.c.str, x.h, x.p, x.pm, x.plen)
		cells++
	}
	t.Logf("sections115\t%d release images\t%d item coordinates", cells, items)
}
func TestMA115SectionGeometry(t *testing.T) {
	r := rand.New(rand.NewSource(115053))
	total := 0
	for n := range 3600 {
		f := &repCLFile{Size: 1500, HasBlob: n%3 != 0, HasStr: n%5 != 0, HasUS: n%6 != 0, HasGUID: n%7 != 0}
		d := make([]byte, r.Intn(128))
		for j := range d {
			if r.Intn(3) != 0 {
				d[j] = byte(1 + r.Intn(252))
			}
		}
		f.Str = repCLStream{Off: 400, Size: int64(len(d))}
		f.Blob = repCLStream{Off: 450, Size: int64(60 + r.Intn(10))}
		f.US = repCLStream{Off: 610, Size: 65}
		f.GUID = repCLStream{Off: int64(380 + n%3*40), Size: int64(r.Intn(81))}
		h := &repCLHeapView{}
		for j := range r.Intn(15) {
			h.Blobs = append(h.Blobs, repCLBlobEntry{Off: uint32(j * 3)})
		}
		for j := range r.Intn(15) {
			h.USes = append(h.USes, repCLBlobEntry{Off: uint32(j * 4)})
		}
		for j := range repCLNumTables {
			rows := uint32(r.Intn(10))
			if r.Intn(3) == 0 {
				rows = 0
			}
			off := int64(300 + r.Intn(96))
			if n%3 == 0 {
				off = 350 + int64(r.Intn(2))
			}
			f.Tables[j].Rows = rows
			f.Tables[j].Off = off
			f.Tables[j].RowSize = 3 + r.Intn(12)
		}
		var b []repCLbodyGeom
		for j := range r.Intn(40) {
			off := int64(268 + r.Intn(480))
			e := off + int64(16+r.Intn(150))
			opaque := r.Intn(7) == 0
			if opaque && r.Intn(2) == 0 {
				e = 0
			}
			b = append(b, repCLbodyGeom{Row: uint32(j + 1), Off: off, End: e, Opaque: opaque})
		}
		regs := []repCLRegion{{0, 60}, {200, 23}, {450, 28}, {1050, 42}}
		if n%4 == 0 {
			r.Shuffle(len(regs), func(a, b int) { regs[a], regs[b] = regs[b], regs[a] })
		}
		if n%3 == 0 {
			r.Shuffle(len(h.Blobs), func(a, b int) { h.Blobs[a], h.Blobs[b] = h.Blobs[b], h.Blobs[a] })
		}
		total += compareSections115(t, fmt.Sprint(n), f, d, h, b, repCLposMap{regs}, 1347)
	}
	t.Logf("sections115 synthetic\t3600 cases\t%d exact item coordinates", total)
}

type read115 struct {
	start int64
	n     int
}
type rdr115 struct {
	r      *bytes.Reader
	fail   int
	events []read115
}

var err115 = errors.New("reader interruption control")

func (r *rdr115) ReadAt(b []byte, o int64) (int, error) {
	i := len(r.events)
	r.events = append(r.events, read115{o, len(b)})
	if i == r.fail {
		return 0, err115
	}
	return r.r.ReadAt(b, o)
}
func comparePred115(t *testing.T, f *repCLFile, d []byte, off []int64, fail int) int {
	t.Helper()
	x := &rdr115{r: bytes.NewReader(d), fail: fail}
	y := &rdr115{r: bytes.NewReader(d), fail: fail}
	a := &repCLclrSource{r: x, size: int64(len(d)), lo: -1}
	b := &repCLclrSource{r: y, size: int64(len(d)), lo: -1}
	for _, q := range off {
		o, e := pred115Reference(f, a, q)
		p, g := repCLbodyPredAt(f, b, q)
		if o != p || fmt.Sprint(e) != fmt.Sprint(g) || errors.Is(e, err115) != errors.Is(g, err115) || a.lo != b.lo {
			t.Fatalf("body predictor %d %d/%d %v/%v windows=%d/%d", q, o, p, e, g, a.lo, b.lo)
		}
	}
	if !reflect.DeepEqual(x.events, y.events) {
		t.Fatal("predictor changed ordered read calls", x.events, y.events)
	}
	return len(x.events)
}
func TestMA115Predictor(t *testing.T) {
	b := make([]byte, 3*65536+3)
	for j := range b {
		if j%11 == 6 {
			b[j] = 42
		}
	}
	f := &repCLFile{Size: int64(len(b)), Secs: []repPESection{{RawOff: 3, RawSize: uint32(len(b) - 3), RVA: 0x2000}}}
	levels := []int64{-1, 0, 1, 4, 6, 10, 61, 65532, 65534, 65535, 65536, 65537, 65539, 131071, 131072, int64(len(b) - 4), int64(len(b) - 1), int64(len(b)), int64(len(b) + 1)}
	for fail := -1; fail < 4; fail++ {
		comparePred115(t, f, b, levels[1:], fail)
		comparePred115(t, f, b, levels, fail)
	}
	var n, reads int
	for _, name := range files115(t) {
		x := load115(t, name)
		v := make([]int64, 0, len(x.p))
		for _, k := range x.p {
			if k.End > 0 {
				v = append(v, k.End)
			}
		}
		reads += comparePred115(t, x.f, x.d, v, -1)
		n += len(v)
	}
	t.Logf("predict115\t%d native positions\t%d ordered reads\t%d synthetic edge positions", n, reads, 5*(2*len(levels)-1))
}
func TestMA115Identities(t *testing.T) {
	for _, name := range files115(t) {
		x := load115(t, name)
		if e := repCLcomputeIdentities(x.c); e != nil {
			t.Fatal(name, e)
		}
		h := sha256.New()
		var n int
		for j := range x.c.IDs {
			for _, a := range x.c.IDs[j] {
				h.Write(a[:])
				n++
			}
		}
		for j, k := range x.c.Marks {
			if k == repCLBlobOpaque {
				continue
			}
			x.c.blobDone[j] = 0
			start := x.c.workUsed
			a := x.c.entry115Reference(j)
			w := x.c.workUsed - start
			if x.c.err != nil {
				t.Fatal(name, j, x.c.err)
			}
			x.c.blobDone[j] = 0
			start = x.c.workUsed
			b := x.c.entryIdentity(j)
			z := x.c.workUsed - start
			if a != b || w != z || x.c.err != nil {
				t.Fatal(name, j, w, z, x.c.err)
			}
			h.Write(a[:])
		}
		t.Logf("identity115\t%s\t%d\t%d\t%x", fname115(name), n, x.c.workUsed, h.Sum(nil))
	}
}

var sink115Sec []repIXSec
var sink115Ctx *repCLCtx
var sink115Id repIXIdentity
var sink115Pos uint32

func BenchmarkMA115Sections(b *testing.B) {
	for _, file := range files115(b) {
		x := load115(b, file)
		b.Run(fname115(file), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				sink115Sec = repCLbuildSecsAt(x.f, x.c.str, x.h, x.p, x.pm, x.plen)
			}
		})
	}
}
func BenchmarkMA115Context(b *testing.B) {
	for _, file := range files115(b) {
		x := load115(b, file)
		b.Run(fname115(file), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				c, e := ctx115(x.f, x.d)
				if e != nil {
					b.Fatal(e)
				}
				if e = repCLcomputeIdentities(c); e != nil {
					b.Fatal(e)
				}
				sink115Ctx = c
			}
		})
	}
}
func BenchmarkMA115Signatures(b *testing.B) {
	for _, file := range files115(b) {
		x := load115(b, file)
		if e := repCLcomputeIdentities(x.c); e != nil {
			b.Fatal(e)
		}
		var ids []int
		for i, k := range x.c.Marks {
			if k != repCLBlobOpaque {
				ids = append(ids, i)
			}
		}
		b.Run(fname115(file), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				x.c.workUsed = 0
				for _, i := range ids {
					x.c.blobDone[i] = 0
					sink115Id = x.c.entryIdentity(i)
				}
				if x.c.err != nil {
					b.Fatal(x.c.err)
				}
			}
		})
	}
}
func BenchmarkMA115Predictor(b *testing.B) {
	for _, file := range files115(b) {
		x := load115(b, file)
		b.Run(fname115(file), func(b *testing.B) {
			r := bytes.NewReader(x.d)
			s := &repCLclrSource{r: r, size: int64(len(x.d)), lo: -1}
			b.ReportAllocs()
			for b.Loop() {
				s.lo = -1
				for _, p := range x.p {
					if p.End > 0 {
						v, e := repCLbodyPredAt(x.f, s, p.End)
						if e != nil {
							b.Fatal(e)
						}
						sink115Pos = v
					}
				}
			}
		})
	}
}

var _ io.ReaderAt = (*rdr115)(nil)

func TestMA115Prefix(t *testing.T) {
	for _, n := range []int{0, 1, 2, 127, 128, 129, 255, 16383, 16384, 16385, 32768, 1 << 20} {
		b := make([]byte, n)
		for i := range b {
			b[i] = byte(i*37 + int(i>>8))
		}
		want := append(binary.AppendUvarint(nil, uint64(len(b))), b...)
		got := repCLlp(b)
		if !bytes.Equal(want, got) {
			t.Fatal(n, "length-prefixed bytes differ")
		}
	}
}
