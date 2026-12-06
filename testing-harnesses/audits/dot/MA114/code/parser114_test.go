package main

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"math/rand"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"
)

type read114 struct {
	at        int64
	size, got int
	err       string
}
type rdr114 struct {
	data        []byte
	calls       []read114
	fail, short int
	want        error
}

func (r *rdr114) ReadAt(p []byte, at int64) (int, error) {
	var n int
	var e error
	switch {
	case len(r.calls) == r.fail:
		e = r.want
	case len(r.calls) == r.short && len(p) > 0:
		q := len(p) / 2
		n, e = bytes.NewReader(r.data).ReadAt(p[:q], at)
		if e == nil {
			e = io.EOF
		}
	default:
		n, e = bytes.NewReader(r.data).ReadAt(p, at)
	}
	r.calls = append(r.calls, read114{at, len(p), n, fmt.Sprint(e)})
	return n, e
}
func cases114(t testing.TB) []string {
	t.Helper()
	var all []string
	for _, g := range strings.Split(os.Getenv("MA114_DLL"), ":") {
		if g == "" {
			continue
		}
		q, e := filepath.Glob(g)
		if e != nil {
			t.Fatal(e)
		}
		all = append(all, q...)
	}
	sort.Strings(all)
	if len(all) == 0 {
		t.Skip("set MA114_DLL")
	}
	return all
}
func name114(path string) string {
	p := filepath.Base(path)
	if p == "raw" {
		p = filepath.Base(filepath.Dir(path))
	}
	return strings.TrimSuffix(p, ".dll")
}

var err114 = errors.New("transient reader failure")

func TestMA114Parser(t *testing.T) {
	nfiles, ncalls, nft := 0, 0, 0
	for _, file := range cases114(t) {
		d, e := os.ReadFile(file)
		if e != nil {
			t.Fatal(e)
		}
		run := func(fail, short int) int {
			t.Helper()
			a := &rdr114{data: d, fail: fail, short: short, want: err114}
			b := &rdr114{data: d, fail: fail, short: short, want: err114}
			x, ex := parse114Reference(a, int64(len(d)), repCLLimits{})
			y, ey := repCLParse(b, int64(len(d)), repCLLimits{})
			if fmt.Sprint(ex) != fmt.Sprint(ey) || errors.Is(ex, err114) != errors.Is(ey, err114) || !reflect.DeepEqual(a.calls, b.calls) || !reflect.DeepEqual(x, y) {
				t.Fatalf("%s fail=%d short=%d errors %v/%v calls %v/%v geometry-equal=%v", file, fail, short, ex, ey, a.calls, b.calls, reflect.DeepEqual(x, y))
			}
			if fail < 0 && short < 0 && y == nil {
				t.Fatalf("%s not accepted: %v", file, ey)
			}
			if y != nil {
				for i, table := range y.Tables {
					if len(table.Cols) == 0 {
						continue
					}
					j := len(table.Cols) - 1
					table.Cols[j].W ^= 1
					if table.Cols[j] == x.Tables[i].Cols[j] {
						t.Fatal("reference unexpectedly aliased")
					}
					table.Cols[j].W ^= 1
				}
				if !reflect.DeepEqual(x, y) {
					t.Fatal("column layouts were not restored")
				}
			}
			return len(a.calls)
		}
		c := run(-1, -1)
		for i := range c {
			run(i, -1)
			run(-1, i)
			nft += 2
		}
		nfiles++
		ncalls += c
	}
	t.Logf("parser114\t%d images\t%d ordered ordinary reads\t%d fault or short-read comparisons", nfiles, ncalls, nft)
}
func source114(t testing.TB, file string) ([]byte, *repCLFile, *repCLHeapView, []repCLBodyInfo) {
	t.Helper()
	d, e := os.ReadFile(file)
	if e != nil {
		t.Fatal(e)
	}
	r := bytes.NewReader(d)
	f, e := repCLParse(r, int64(len(d)), repCLLimits{})
	if e != nil {
		t.Fatal(file, e)
	}
	s := &repCLclrSource{r: r, size: int64(len(d)), lo: -1}
	c, e := repCLnewCtxAt(f, s, 0)
	if e != nil {
		t.Fatal(file, e)
	}
	b, e := repCLcompactFindBodiesAt(f, s, false)
	if e != nil {
		t.Fatal(file, e)
	}
	return d, f, c.HV, b
}
func compareBody114(t *testing.T, f *repCLFile, h *repCLHeapView, body []repCLBodyInfo) {
	t.Helper()
	a, b := append([]repCLBodyInfo(nil), body...), append([]repCLBodyInfo(nil), body...)
	var readsA, readsB []uint32
	body114Reference(f, h, a, func(q *repCLBodyInfo) uint32 { readsA = append(readsA, q.Row); return q.Body.LocalTok })
	repCLvalidatePhysicalBodies(f, h, b, func(q *repCLBodyInfo) uint32 { readsB = append(readsB, q.Row); return q.Body.LocalTok })
	if !reflect.DeepEqual(a, b) || !reflect.DeepEqual(readsA, readsB) {
		t.Fatal("body states or ordered local-token callbacks differ")
	}
}
func valShape114(b []repCLBodyInfo) (ordered bool, valid, aliases int) {
	m := map[int64]bool{}
	var last int64
	ordered = true
	for _, x := range b {
		if x.Opaque {
			continue
		}
		if valid > 0 && x.Body.Off < last {
			ordered = false
		}
		valid++
		last = x.Body.Off
		if m[last] {
			aliases++
		}
		m[last] = true
	}
	return
}
func TestMA114Bodies(t *testing.T) {
	r := rand.New(rand.NewSource(114))
	orders := 0
	for _, file := range cases114(t) {
		_, f, h, b := source114(t, file)
		ord, valid, aliases := valShape114(b)
		if ord {
			orders++
		}
		t.Logf("body114\t%s\t%d\t%d\t%d\t%t", name114(file), len(b), valid, aliases, ord)
		compareBody114(t, f, h, b)
		q := append([]repCLBodyInfo(nil), b...)
		r.Shuffle(len(q), func(i, j int) { q[i], q[j] = q[j], q[i] })
		compareBody114(t, f, h, q)
	}
	t.Logf("body114-real-ordered\t%d", orders)
}
func TestMA114BodyGeometry(t *testing.T) {
	r := rand.New(rand.NewSource(99114))
	f := &repCLFile{Excised: []repCLRegion{{0, 39}, {118, 15}, {200, 5}, {290, 2}}}
	h := &repCLHeapView{USAt: repCLMakeHeapIndex([]repCLBlobEntry{{Off: 1}, {Off: 2}, {Off: 119}})}
	f.Tables[repCLTMethodDef].Rows = 20
	for range 1800 {
		n := r.Intn(257)
		b := make([]repCLBodyInfo, n)
		for i := range b {
			a := int64(r.Intn(201) * 2)
			p := repCLBody{Off: a, End: a + int64(r.Intn(16)+1), CodeOff: a + 1}
			if r.Intn(4) == 0 {
				p.LocalOff = a + 1
				p.LocalTok = uint32(r.Intn(3))
			}
			if r.Intn(3) == 0 {
				p.Toks = []repCLTokSlot{{Off: a + 2, Class: repCLTkString, Val: 0x70000000 | uint32(1+r.Intn(3))}}
			}
			if r.Intn(3) == 0 {
				p.Clauses = []repCLClause{{TokOff: a + 5, TokVal: 0}}
			}
			b[i] = repCLBodyInfo{Row: uint32(i + 1), Body: p, Opaque: r.Intn(13) == 0}
		}
		compareBody114(t, f, h, b)
		sort.SliceStable(b, func(i, j int) bool { return b[i].Body.Off < b[j].Body.Off })
		compareBody114(t, f, h, b)
	}
	t.Log("body114 synthetic order and alias controls: 3600")
}

var sink114f *repCLFile
var sink114b []repCLBodyInfo

func BenchmarkMA114Parser(b *testing.B) {
	for _, file := range cases114(b) {
		d, e := os.ReadFile(file)
		if e != nil {
			b.Fatal(e)
		}
		b.Run(name114(file), func(b *testing.B) {
			r := bytes.NewReader(d)
			b.ReportAllocs()
			for b.Loop() {
				f, e := repCLParse(r, int64(len(d)), repCLLimits{})
				if e != nil {
					b.Fatal(e)
				}
				sink114f = f
			}
		})
	}
}
func BenchmarkMA114Bodies(b *testing.B) {
	for _, file := range cases114(b) {
		_, f, h, bs := source114(b, file)
		b.Run(name114(file), func(b *testing.B) {
			q := make([]repCLBodyInfo, len(bs))
			b.ReportAllocs()
			for b.Loop() {
				copy(q, bs)
				repCLvalidatePhysicalBodies(f, h, q, func(x *repCLBodyInfo) uint32 { return x.Body.LocalTok })
				sink114b = q
			}
		})
	}
}
