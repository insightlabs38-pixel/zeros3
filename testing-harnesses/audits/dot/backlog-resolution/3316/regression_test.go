package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math/bits"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"testing"
)

type fvGolden3316 struct {
	Name                string
	Dim, MaxDef, MaxRep int
	Levels              []int
	Values              []string
}

// Read-only semantic glue uses the existing replay page parser and query delta
// primitives. No new wire recipe. Strict exact length checks on the delta arms.
func fvDeltaLevels3316(p *repPQPage, s repPQcolSpec, b []byte) ([]uint8, int, error) {
	n := int(p.NumValues)
	if n < 0 || n > repPQMaxPageValues || s.MaxDef <= 0 || s.MaxRep <= 0 {
		return nil, 0, fmt.Errorf("unexpected vector levels")
	}
	var r, d []byte
	if p.Type == repPQPageDataV2 {
		if p.RepLen < 0 || p.DefLen < 0 || int64(p.RepLen)+int64(p.DefLen) != int64(len(b)) {
			return nil, 0, fmt.Errorf("v2 level lengths")
		}
		r, d = b[:p.RepLen], b[p.RepLen:]
	} else {
		if len(b) < 8 {
			return nil, 0, fmt.Errorf("v1 level lengths")
		}
		a := int(binary.LittleEndian.Uint32(b))
		if a > len(b)-8 {
			return nil, 0, fmt.Errorf("v1 repetition")
		}
		r = b[4 : 4+a]
		b = b[4+a:]
		if int(binary.LittleEndian.Uint32(b)) != len(b)-4 {
			return nil, 0, fmt.Errorf("v1 definition")
		}
		d = b[4:]
	}
	rv, _, _, rn, e := repPQhybridDecode(r, bits.Len(uint(s.MaxRep)), n)
	if e != nil || rn != len(r) {
		return nil, 0, fmt.Errorf("repetition run %v", e)
	}
	dv, _, _, dn, e := repPQhybridDecode(d, bits.Len(uint(s.MaxDef)), n)
	if e != nil || dn != len(d) {
		return nil, 0, fmt.Errorf("definition run %v", e)
	}
	out := make([]uint8, n)
	count := 0
	for i, v := range dv {
		if int(v) > s.MaxDef || int(rv[i]) > s.MaxRep {
			return nil, 0, fmt.Errorf("level range")
		}
		out[i] = uint8(int(rv[i])*(s.MaxDef+1) + int(v))
		if int(v) == s.MaxDef {
			count++
		}
	}
	return out, count, nil
}
func fvDeltaFixed3316(b []byte, n, width int) ([][]byte, error) {
	lengths := func() ([]int, error) {
		var out []int
		k, e := pqDeltas(b, n, true, func(v int64) error {
			if v < 0 || v > int64(width) {
				return fmt.Errorf("fixed delta length")
			}
			out = append(out, int(v))
			return nil
		})
		if e != nil {
			return nil, e
		}
		if k < 0 || k > len(b) || len(out) != n {
			return nil, fmt.Errorf("delta length extent")
		}
		b = b[k:]
		return out, nil
	}
	heads, e := lengths()
	if e != nil {
		return nil, e
	}
	tails, e := lengths()
	if e != nil {
		return nil, e
	}
	var prev []byte
	var out [][]byte
	for i, h := range heads {
		l := tails[i]
		if h > len(prev) || h+l != width || l > len(b) {
			return nil, fmt.Errorf("fixed delta record geometry")
		}
		prev = append(prev[:h], b[:l]...)
		b = b[l:]
		out = append(out, bytes.Clone(prev))
	}
	if len(b) != 0 {
		return nil, fmt.Errorf("trailing delta bytes")
	}
	return out, nil
}
func fvSemanticColumn3316(a *repPQAnalyzer, c *repPQChunk) (levels []int, vals []string, pages []int, continuations int, err error) {
	s := a.spec(c.Col)
	var dict *repPQdict
	err = a.F.Pages(a.R, c, func(p *repPQPage, _ []byte) error {
		lv, v, _, e := a.readPage(c, p, s)
		if e != nil {
			return e
		}
		if p.Type == repPQPageDict {
			if dict != nil {
				return fmt.Errorf("extra dictionary")
			}
			records, n, e := repPQdecodePlain(s, v, int(p.NumValues), a.Lim)
			if e != nil || n != len(v) {
				return fmt.Errorf("dictionary decode %v", e)
			}
			dict = repPQnewDict(records)
			return nil
		}
		if p.Type != repPQPageData && p.Type != repPQPageDataV2 {
			return fmt.Errorf("unexpected page type")
		}
		var defs []uint8
		var records [][]byte
		var present int
		switch p.Enc {
		case repPQEncDeltaBin, repPQEncDeltaBA:
			defs, present, e = fvDeltaLevels3316(p, s, lv)
			if e != nil {
				return e
			}
			if p.Enc == repPQEncDeltaBin {
				if s.Phys != repPQTInt32 && s.Phys != repPQTInt64 {
					return fmt.Errorf("delta physical")
				}
				used, e := pqDeltas(v, present, s.Phys == repPQTInt32, func(x int64) error {
					if s.Phys == repPQTInt32 {
						records = append(records, binary.LittleEndian.AppendUint32(nil, uint32(x)))
					} else {
						records = append(records, binary.LittleEndian.AppendUint64(nil, uint64(x)))
					}
					return nil
				})
				if e != nil || used != len(v) {
					return fmt.Errorf("delta exact length %d/%d %v", used, len(v), e)
				}
			} else {
				if s.Phys != repPQTFixedLen {
					return fmt.Errorf("delta fixed physical")
				}
				records, e = fvDeltaFixed3316(v, present, s.TypeLen)
				if e != nil {
					return e
				}
			}
		default:
			pc, _, e := repPQdecodePage(p, s, dict, lv, v, a.Lim)
			if e != nil {
				return e
			}
			defs, present = pc.defs, pc.present
			for i := 0; i < pc.vals.n; i++ {
				records = append(records, bytes.Clone(pc.vals.at(i)))
			}
		}
		if len(records) != present || len(defs) != int(p.NumValues) {
			return fmt.Errorf("page content count")
		}
		if p.Type == repPQPageDataV2 && int(p.NumNulls) != len(defs)-present {
			return fmt.Errorf("v2 null count")
		}
		if len(defs) > 0 && int(defs[0])/(s.MaxDef+1) > 0 {
			continuations++
		}
		pages = append(pages, len(defs))
		for _, d := range defs {
			levels = append(levels, int(d))
		}
		for _, v := range records {
			vals = append(vals, hex.EncodeToString(v))
		}
		return nil
	})
	return
}
func TestBacklogOfficialFiniteVector3316(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	path := "/tmp/zs-resume/studies/3316"
	raw, e := os.ReadFile(filepath.Join(path, "expected.json"))
	must(e)
	var expected []fvGolden3316
	must(json.Unmarshal(raw, &expected))
	if len(expected) != 14 {
		t.Fatal("official expected columns")
	}
	for i, name := range []string{"finite_vector_v1.parquet", "finite_vector_v2.parquet"} {
		b, e := os.ReadFile(filepath.Join(path, name))
		must(e)
		pin := []string{"32b921b33aa197e3a7e40e0850389964725fd0f706ce3aa6ef21cb4e2ee79f36", "d681ff24121e1f2dec67fecfcfab9bf91938b1c0ec69fe10c00ec385be340e1e"}[i]
		if fmt.Sprintf("%x", sha256.Sum256(b)) != pin {
			t.Fatal("actual official pin")
		}
		rd := bytes.NewReader(b)
		read := func(o, n int64) ([]byte, error) {
			if o < 0 || n < 0 || o > int64(len(b)) || n > int64(len(b))-o {
				return nil, fmt.Errorf("range")
			}
			return b[o : o+n], nil
		}
		m, e := pqReadMeta(int64(len(b)), read, 0)
		must(e)
		var dims []int
		for _, q := range m.schema {
			if l, ok := tcGet[*tcFields](q, 10); ok && len(*l) == 1 && (*l)[0].id == 20 {
				g, ok := (*l)[0].v.(*tcFields)
				if !ok {
					t.Fatal("logical parameter")
				}
				n, ok := tcGet[int64](g, 1)
				if !ok || n <= 0 {
					t.Fatal("vector length")
				}
				dims = append(dims, int(n))
			}
		}
		if len(dims) != 14 {
			t.Fatal("annotation count", dims)
		}
		for j, d := range dims {
			if d != expected[j].Dim {
				t.Fatal(d, expected[j])
			}
		}
		f, e := repPQOpen(rd, int64(len(b)), repPQLimits{})
		must(e)
		if f.NumRows != 6 || len(f.RowGroups) != 1 || len(f.Columns) != 14 {
			t.Fatal("actual geometry")
		}
		var opaque int
		for j, c := range f.Columns {
			w := expected[j]
			if c.Path[0] != w.Name || c.MaxDef != w.MaxDef || c.MaxRep != w.MaxRep {
				t.Fatal("actual path/level shape", c, w)
			}
			a := repPQNewAnalyzer(rd, f, repPQLimits{})
			lv, v, pages, cont, e := fvSemanticColumn3316(a, &f.RowGroups[0].Chunks[j])
			must(e)
			if !slices.Equal(lv, w.Levels) || !slices.Equal(v, w.Values) {
				t.Fatal("actual semantic leaf", name, w.Name, lv, w.Levels, v, w.Values)
			}
			if i == 0 && j == 0 && (!slices.Equal(pages, []int{3, 4, 23}) || cont != 2) {
				t.Fatal("actual vector spans pages", pages, cont)
			}
			a = repPQNewAnalyzer(rd, f, repPQLimits{})
			var got []int
			var rawVals []string
			cb := func(b []byte, n int) error {
				u, k := binary.Uvarint(b)
				if k != len(b) || int(u>>4) != n {
					return fmt.Errorf("run")
				}
				for range n {
					got = append(got, int(u&15))
				}
				return nil
			}
			op, e := a.Content(&f.RowGroups[0].Chunks[j], func(b []byte) error { rawVals = append(rawVals, hex.EncodeToString(b)); return nil }, cb)
			must(e)
			if op {
				opaque++
			} else {
				must(a.FinishColumn(j, cb))
				if !reflect.DeepEqual(got, w.Levels) || !reflect.DeepEqual(rawVals, w.Values) {
					t.Fatal("existing replay semantic values differ", c.Path)
				}
			}
			t.Logf("%s %s dim=%d records=%d values=%d pages=%v continuations=%d replay_opaque=%t", name, w.Name, w.Dim, len(lv), len(v), pages, cont, op)
		}
		t.Logf("actual %s semantic all14 exact existing replay opaque=%d", name, opaque)
		desc, e := pqDescribe(int64(len(b)), read)
		must(e)
		t.Logf("existing dataset physical description=%s", desc.root.String())
		cols := [][]string{{"vector_float", "vector_nullable", "vector_list"}, {"vector_i32", "vector_flba_decimal", "vector_list"}}[i]
		ranges, n, e := pqProject(int64(len(b)), read, cols, nil)
		must(e)
		var result []byte
		for _, q := range ranges {
			if q.Source == nil {
				result = append(result, q.Data...)
			} else {
				p, e := read(q.Offset, *q.Length)
				must(e)
				result = append(result, p...)
			}
		}
		if int64(len(result)) != n {
			t.Fatal("selected extent")
		}
		out := filepath.Join(path, "native-outputs")
		must(os.MkdirAll(out, 0700))
		must(os.WriteFile(filepath.Join(out, []string{"v1-selected.parquet", "v2-selected.parquet"}[i]), result, 0600))
	}
}
