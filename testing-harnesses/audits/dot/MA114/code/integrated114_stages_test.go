package main

import (
	"bytes"
	"fmt"
	"os"
	"reflect"
	"testing"
)

type collector114 func(*repCLFile, *repCLclrSource, bool) ([]repCLBodyInfo, error)

func TestMA114CollectAblation(t *testing.T) {
	cells := 0
	for _, file := range cases114(t) {
		d, f, _, _ := source114(t, file)
		for _, mode := range []string{"ordinary", "reverse", "aliases", "fall-back-late"} {
			data := append([]byte(nil), d...)
			tab := repCLTMethodDef
			n := f.Rows(tab)
			if n < 4 {
				t.Fatal("too few rows", file)
			}
			switch mode {
			case "reverse":
				for i := uint32(1); i <= n; i++ {
					if e := f.PutCol(data, tab, i, 0, f.Col(d, tab, n+1-i, 0)); e != nil {
						t.Fatal(e)
					}
				}
			case "aliases":
				for i := uint32(2); i <= n; i += 3 {
					if e := f.PutCol(data, tab, i, 0, f.Col(d, tab, i-1, 0)); e != nil {
						t.Fatal(e)
					}
				}
			case "fall-back-late":
				if e := f.PutCol(data, tab, n, 0, f.Col(d, tab, 1, 0)); e != nil {
					t.Fatal(e)
				}
			}
			for _, strict := range []bool{false, true} {
				run := func(fn collector114) ([]repCLBodyInfo, []read114, int64, int64, error) {
					r := &rdr114{data: data, short: -1, fail: -1}
					s := &repCLclrSource{r: r, size: int64(len(data)), lo: -1}
					v, e := fn(f, s, strict)
					return v, r.calls, s.bodyWork, s.bodyRefs, e
				}
				a, ar, aw, az, ae := run(collect114Reference)
				for _, trial := range []collector114{repCLcompactFindBodiesAt, collect114Advanced} {
					c, cr, cw, cz, ce := run(trial)
					if !reflect.DeepEqual(a, c) || !reflect.DeepEqual(ar, cr) || aw != cw || az != cz || fmt.Sprint(ae) != fmt.Sprint(ce) {
						t.Fatalf("%s %s strict=%v body=%t reads=%t budgets=%d/%d,%d/%d err=%v/%v", file, mode, strict, reflect.DeepEqual(a, c), reflect.DeepEqual(ar, cr), aw, cw, az, cz, ae, ce)
					}
					cells++
				}
			}
		}
	}
	t.Logf("collector114\t%d original/alias/order and budget comparisons", cells)
}
func ctx114(t testing.TB, f *repCLFile, d []byte, r *rdr114) *repCLCtx {
	t.Helper()
	s := &repCLclrSource{r: r, size: int64(len(d)), lo: -1}
	c, e := repCLnewCtxAt(f, s, 0)
	if e != nil {
		t.Fatal(e)
	}
	return c
}
func TestMA114MarksAblation(t *testing.T) {
	cells := 0
	for _, file := range cases114(t) {
		d, f, _, _ := source114(t, file)
		run := func(mode int) ([]byte, []read114, error) {
			r := &rdr114{data: d, short: -1, fail: -1}
			c := ctx114(t, f, d, r)
			r.calls = nil
			var v []byte
			switch mode {
			case -1:
				v = marks114Reference(c)
			case 0:
				v = repCLderiveMarksAt(c)
			default:
				v = marks114Advanced(c, mode)
			}
			return v, r.calls, c.err
		}
		a, ar, ae := run(-1)
		if f.HasBlob && len(a) == 0 {
			t.Fatal(file, "no marks")
		}
		for m := 0; m <= 3; m++ {
			b, br, be := run(m)
			if !bytes.Equal(a, b) || !reflect.DeepEqual(ar, br) || fmt.Sprint(ae) != fmt.Sprint(be) {
				t.Fatal(file, m, "marks/source difference")
			}
			cells++
		}
	}
	t.Logf("marks114\t%d stock/packed/scratch exact comparisons", cells)
}

var sink114marks []byte

func BenchmarkMA114MarksAblation(b *testing.B) {
	for _, file := range cases114(b) {
		d, e := os.ReadFile(file)
		if e != nil {
			b.Fatal(e)
		}
		r := bytes.NewReader(d)
		f, e := repCLParse(r, int64(len(d)), repCLLimits{})
		if e != nil {
			b.Fatal(e)
		}
		for m := range 4 {
			b.Run(name114(file)+"/"+[]string{"stock", "scratch", "packed", "both"}[m], func(b *testing.B) {
				s := &repCLclrSource{r: r, size: int64(len(d)), lo: -1}
				c, e := repCLnewCtxAt(f, s, 0)
				if e != nil {
					b.Fatal(e)
				}
				b.ReportAllocs()
				for b.Loop() {
					s.lo = -1
					if m == 0 {
						sink114marks = repCLderiveMarksAt(c)
					} else {
						sink114marks = marks114Advanced(c, m)
					}
				}
			})
		}
	}
}
func BenchmarkMA114CollectAblation(b *testing.B) {
	for _, file := range cases114(b) {
		d, e := os.ReadFile(file)
		if e != nil {
			b.Fatal(e)
		}
		f, e := repCLParse(bytes.NewReader(d), int64(len(d)), repCLLimits{})
		if e != nil {
			b.Fatal(e)
		}
		for i, fn := range []collector114{repCLcompactFindBodiesAt, collect114Advanced} {
			b.Run(name114(file)+"/"+[]string{"stock", "grouped"}[i], func(b *testing.B) {
				r := bytes.NewReader(d)
				b.ReportAllocs()
				for b.Loop() {
					s := &repCLclrSource{r: r, size: int64(len(d)), lo: -1}
					v, e := fn(f, s, false)
					if e != nil {
						b.Fatal(e)
					}
					sink114b = v
				}
			})
		}
	}
}
