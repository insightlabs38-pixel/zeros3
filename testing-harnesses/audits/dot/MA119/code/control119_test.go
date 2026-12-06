package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"math/bits"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"testing"
)

type census119 func(*repCLCtx, []repCLSlot) ([]int, error)

func map119(c *repCLCtx, q []repCLSlot) ([]int, error) {
	var out []int
	seen := map[uint32]struct{}{}
	for i := range q {
		s := &q[i]
		if s.Sp != repCLSpStr {
			continue
		}
		v := int(s.Val)
		if v >= len(c.str) {
			return nil, repCLunsup("#Strings offset %d outside the heap", v)
		}
		if v == 0 || c.str[v-1] == 0 {
			continue
		}
		if _, ok := seen[s.Val]; !ok {
			seen[s.Val] = struct{}{}
			out = append(out, v)
		}
	}
	if out == nil {
		out = []int{}
	}
	slices.Sort(out)
	return out, nil
}
func sort119(c *repCLCtx, q []repCLSlot) ([]int, error) {
	var out []int
	for i := range q {
		s := &q[i]
		if s.Sp != repCLSpStr {
			continue
		}
		v := int(s.Val)
		if v >= len(c.str) {
			return nil, repCLunsup("#Strings offset %d outside the heap", v)
		}
		if v != 0 && c.str[v-1] != 0 {
			out = append(out, v)
		}
	}
	if out == nil {
		out = []int{}
	}
	slices.Sort(out)
	return slices.Compact(out), nil
}
func dense119(c *repCLCtx, q []repCLSlot) ([]int, error) {
	if len(c.str) > 1<<20 {
		return map119(c, q)
	}
	var marks []uint64
	count := 0
	for i := range q {
		s := &q[i]
		if s.Sp != repCLSpStr {
			continue
		}
		v := int(s.Val)
		if v >= len(c.str) {
			return nil, repCLunsup("#Strings offset %d outside the heap", v)
		}
		if v == 0 || c.str[v-1] == 0 {
			continue
		}
		if marks == nil {
			marks = make([]uint64, (len(c.str)+63)/64)
		}
		w, m := v>>6, uint64(1)<<uint(v&63)
		if marks[w]&m == 0 {
			marks[w] |= m
			count++
		}
	}
	out := make([]int, 0, count)
	for i, w := range marks {
		for w != 0 {
			out = append(out, i*64+bits.TrailingZeros64(w))
			w &= w - 1
		}
	}
	return out, nil
}
func sparse119(c *repCLCtx, q []repCLSlot) ([]int, error) {
	// One mapped word per nonempty block, without allocating by heap span.
	words := map[uint32]uint64{}
	count := 0
	for i := range q {
		s := &q[i]
		if s.Sp != repCLSpStr {
			continue
		}
		v := int(s.Val)
		if v >= len(c.str) {
			return nil, repCLunsup("#Strings offset %d outside the heap", v)
		}
		if v == 0 || c.str[v-1] == 0 {
			continue
		}
		w, m := s.Val>>6, uint64(1)<<uint(v&63)
		if b := words[w]; b&m == 0 {
			words[w] = b | m
			count++
		}
	}
	keys := make([]uint32, 0, len(words))
	for i := range words {
		keys = append(keys, i)
	}
	slices.Sort(keys)
	out := make([]int, 0, count)
	for _, i := range keys {
		w := words[i]
		for w != 0 {
			out = append(out, int(i)*64+bits.TrailingZeros64(w))
			w &= w - 1
		}
	}
	return out, nil
}
func classes119(s *repCLSlot) int {
	switch s.Sp {
	case repCLSpStr:
		return repCLClsStr
	case repCLSpGuid:
		return repCLClsGuid
	case repCLSpUS:
		return repCLClsUS
	case repCLSpBlob:
		return repCLClsBlob
	case repCLSpLayout:
		return repCLClsLayout
	}
	switch s.Table {
	case repCLTabEmb:
		return repCLClsSigRef
	case repCLTabIL:
		return repCLClsToken
	}
	if s.Set < repCLNumTables {
		return repCLClsTable
	}
	return repCLClsCoded
}

var classes119Dir = [int(repCLSpLayout) + 1]uint8{
	repCLSpStr: repCLClsStr + 1, repCLSpGuid: repCLClsGuid + 1, repCLSpUS: repCLClsUS + 1, repCLSpBlob: repCLClsBlob + 1, repCLSpLayout: repCLClsLayout + 1,
}

func classDir119(s *repCLSlot) int {
	if int(s.Sp) < len(classes119Dir) {
		if c := classes119Dir[s.Sp]; c != 0 {
			return int(c) - 1
		}
	}
	if s.Table == repCLTabEmb {
		return repCLClsSigRef
	}
	if s.Table == repCLTabIL {
		return repCLClsToken
	}
	if s.Set < repCLNumTables {
		return repCLClsTable
	}
	return repCLClsCoded
}
func checkTail119(f *repCLFile, all []repCLSlot) error {
	var end int64
	regs := f.Excised
	i := 0
	for ; i < len(all) && len(regs) > 0; i++ {
		s := &all[i]
		if s.Len == 0 {
			continue
		}
		if s.Off < end {
			return repCLunsup("overlapping reference slots at %d", s.Off)
		}
		end = s.Off + int64(s.Len)
		for len(regs) > 0 && regs[0].End() <= s.Off {
			regs = regs[1:]
		}
		if len(regs) > 0 && regs[0].Off < end {
			return repCLunsup("reference slot at %d inside a header region", s.Off)
		}
	}
	for ; i < len(all); i++ {
		s := &all[i]
		if s.Len == 0 {
			continue
		}
		if s.Off < end {
			return repCLunsup("overlapping reference slots at %d", s.Off)
		}
		end = s.Off + int64(s.Len)
	}
	return nil
}
func checkGuard119(f *repCLFile, all []repCLSlot) error {
	var end int64
	regs := f.Excised
	for i := range all {
		s := &all[i]
		if s.Len == 0 {
			continue
		}
		if s.Off < end {
			return repCLunsup("overlapping reference slots at %d", s.Off)
		}
		end = s.Off + int64(s.Len)
		if len(regs) == 0 {
			continue
		}
		for len(regs) > 0 && regs[0].End() <= s.Off {
			regs = regs[1:]
		}
		if len(regs) > 0 && regs[0].Off < end {
			return repCLunsup("reference slot at %d inside a header region", s.Off)
		}
	}
	return nil
}
func load119(t testing.TB) []trace119 {
	t.Helper()
	g := os.Getenv("MA119_TRACES")
	if g == "" {
		t.Skip("set MA119_TRACES")
	}
	fs, e := filepath.Glob(g)
	if e != nil || len(fs) == 0 {
		t.Fatal(g, e)
	}
	_, benchmark := t.(*testing.B)
	var out []trace119
	for _, f := range fs {
		if benchmark && !strings.Contains(f, "CodeAnalysis.Common-4.14.0") && !strings.Contains(f, "Newtonsoft.Json-13.0.4") && !strings.Contains(f, "YamlDotNet-16.3.0") && !strings.Contains(f, "Mono.Cecil-0.11.6") {
			continue
		}
		raw, e := os.ReadFile(f)
		if e != nil {
			t.Fatal(e)
		}
		var x trace119
		if e = gob.NewDecoder(bytes.NewReader(raw)).Decode(&x); e != nil {
			t.Fatal(e)
		}
		out = append(out, x)
	}
	return out
}
func table119(x trace119, q []repCLSlot) []repCLSlot {
	if x.TablePrefix == 0 {
		return q[:0]
	}
	start := sort.Search(len(q), func(i int) bool { return q[i].Off >= x.TableLo })
	end := start + sort.Search(len(q)-start, func(i int) bool { return q[start+i].Off > x.TableHi })
	return q[start:end]
}
func variants119() []struct {
	name  string
	fn    census119
	table bool
} {
	return []struct {
		name  string
		fn    census119
		table bool
	}{{"full-stock", repCLstrExtra, false}, {"extent-stock", repCLstrExtra, true}, {"full-map32", map119, false}, {"extent-map32", map119, true}, {"extent-sort", sort119, true}, {"extent-dense", dense119, true}, {"extent-sparse", sparse119, true}}
}
func err119(e error) string {
	if e != nil {
		return e.Error()
	}
	return ""
}
func TestMA119Exact(t *testing.T) {
	xs := load119(t)
	cases, spans, classes := 0, 0, 0
	for _, x := range xs {
		c := &repCLCtx{str: x.Strings}
		w, e := repCLstrExtra(c, x.Aliases)
		if e != nil {
			t.Fatal(e)
		}
		for _, v := range variants119() {
			q := x.Aliases
			if v.table {
				q = table119(x, q)
			}
			got, e := v.fn(c, q)
			if e != nil || !slices.Equal(got, w) || (got == nil) != (w == nil) {
				t.Fatal(x.File, v.name, e)
			}
			cases++
			// A general offset-bound error in either table prefix or original
			// preserves the original error result and detection order.
			for _, i := range []int{0, len(q) / 2, len(q) - 1} {
				bad := append([]repCLSlot(nil), q...)
				bad[i].Sp, bad[i].Val = repCLSpStr, uint32(len(c.str)+10+i)
				a, b := repCLstrExtra(c, bad)
				u, z := v.fn(c, bad)
				if !slices.Equal(a, u) || err119(b) != err119(z) || (a == nil) != (u == nil) {
					t.Fatal(x.File, v.name, "bounds", i)
				}
				cases++
			}
		}
		f := &repCLFile{Excised: x.Headers}
		for _, fn := range []func(*repCLFile, []repCLSlot) error{checkTail119, checkGuard119} {
			expect := repCLcheckSlots(f, x.Validated)
			got := fn(f, x.Validated)
			if err119(got) != err119(expect) {
				t.Fatal(x.File, got, expect)
			}
			spans += len(x.Validated)
		}
		for _, s := range x.Classes {
			a, b, d := repCLslotClass(&s), classes119(&s), classDir119(&s)
			if a != b || a != d {
				t.Fatal("observed classifier unequal", s, a, b, d)
			}
			classes++
		}
	}
	// All numeric space/table/set combinations, including unassigned values.
	for v := 0; v < 256; v++ {
		for k := 0; k < 256; k++ {
			for a := 0; a < 256; a++ {
				s := repCLSlot{Sp: repCLSpace(v), Table: uint8(k), Set: uint8(a)}
				want := repCLslotClass(&s)
				if want != classDir119(&s) || want != classes119(&s) {
					t.Fatal(s, want)
				}
			}
		}
	}
	t.Logf("EXACT119\t%d\t%d\t%d\t%d", len(xs), cases, spans, classes)
}

var out119 []int
var n119 int

func BenchmarkMA119Census(b *testing.B) {
	for _, x := range load119(b) {
		c := &repCLCtx{str: x.Strings}
		for _, v := range variants119() {
			b.Run(x.File+"/"+v.name, func(b *testing.B) {
				q := x.Aliases
				if v.table {
					q = table119(x, q)
				}
				b.ReportAllocs()
				for b.Loop() {
					o, e := v.fn(c, q)
					if e != nil {
						b.Fatal(e)
					}
					out119 = o
				}
			})
		}
	}
}
func BenchmarkMA119Routes(b *testing.B) {
	for _, x := range load119(b) {
		for _, v := range []struct {
			name string
			fn   func(*repCLSlot) int
		}{{"stock", repCLslotClass}, {"parallel-switch", classes119}, {"directory", classDir119}} {
			b.Run(x.File+"/class-"+v.name, func(b *testing.B) {
				b.ReportAllocs()
				for b.Loop() {
					s := 0
					for i := range x.Classes {
						s += v.fn(&x.Classes[i])
					}
					n119 = s
				}
			})
		}
		for _, v := range []struct {
			name string
			fn   func(*repCLFile, []repCLSlot) error
		}{{"stock", repCLcheckSlots}, {"tail", checkTail119}, {"guard", checkGuard119}} {
			b.Run(x.File+"/validate-"+v.name, func(b *testing.B) {
				f := &repCLFile{Excised: x.Headers}
				b.ReportAllocs()
				for b.Loop() {
					if e := v.fn(f, x.Validated); e != nil {
						b.Fatal(e)
					}
				}
			})
		}
	}
}
func TestMA119Intervals(t *testing.T) {
	for n := 0; n < 18; n++ {
		for r := 0; r < 9; r++ {
			for gap := 0; gap < 12; gap++ {
				f := &repCLFile{}
				for k := 0; k < r; k++ {
					f.Excised = append(f.Excised, repCLRegion{int64(k*8 + gap), int64((k + gap) % 7)})
				}
				var s []repCLSlot
				for k := 0; k < n; k++ {
					s = append(s, repCLSlot{Off: int64(k * (gap%4 + 1)), Len: uint8((k + r) % 5)})
				}
				want := err119(repCLcheckSlots(f, s))
				if got := err119(checkTail119(f, s)); got != want {
					t.Fatal(fmt.Sprint(n, r, gap), want, got)
				}
				if got := err119(checkGuard119(f, s)); got != want {
					t.Fatal(fmt.Sprint(n, r, gap), want, got)
				}
			}
		}
	}
}
