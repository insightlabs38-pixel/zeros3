package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"hash"
	"os"
	"runtime"
	"testing"
	"time"
)

type cell2130 struct {
	present bool
	b       []byte
	n       int64
}

func plain2130(b []byte, n, phys int) ([]cell2130, error) {
	a := make([]cell2130, 0, n)
	for range n {
		switch phys {
		case repPQTInt64:
			if len(b) < 8 {
				return nil, fmt.Errorf("short int64")
			}
			a = append(a, cell2130{present: true, n: int64(binary.LittleEndian.Uint64(b))})
			b = b[8:]
		case repPQTByteArr:
			if len(b) < 4 {
				return nil, fmt.Errorf("short byte array length")
			}
			w := int(binary.LittleEndian.Uint32(b))
			b = b[4:]
			if w < 0 || w > len(b) {
				return nil, fmt.Errorf("byte array length")
			}
			a = append(a, cell2130{present: true, b: append([]byte{}, b[:w]...)})
			b = b[w:]
		default:
			return nil, fmt.Errorf("unsupported physical %d", phys)
		}
	}
	if len(b) != 0 {
		return nil, fmt.Errorf("plain trailing bytes %d", len(b))
	}
	return a, nil
}
func hybrid2130(b []byte, bw, n int) ([]uint32, error) {
	out := make([]uint32, 0, n)
	e := pqRuns(b, bw, n, func(x uint32, n int) error {
		for range n {
			out = append(out, x)
		}
		return nil
	}, func(a []uint32) error { out = append(out, a...); return nil })
	if e != nil {
		return nil, e
	}
	if len(out) != n {
		return nil, fmt.Errorf("hybrid count")
	}
	return out, nil
}
func flat2130(b []byte, codec int64, rows, phys, def int, fpPadding bool) ([]cell2130, error) {
	var out, dict []cell2130
	for len(b) > 0 {
		p, e := repPQParsePageHeader(b, repPQLimits{})
		if e != nil {
			return nil, e
		}
		if p.HdrLen < 0 || p.Comp < 0 || p.Uncomp < 0 || p.HdrLen > len(b) || int(p.Comp) > len(b)-p.HdrLen {
			return nil, fmt.Errorf("page bounds")
		}
		pay := b[p.HdrLen : p.HdrLen+int(p.Comp)]
		b = b[p.HdrLen+int(p.Comp):]
		if p.Type == repPQPageIndex {
			continue
		}
		if p.NumValues < 0 {
			return nil, fmt.Errorf("page count")
		}
		n := int(p.NumValues)
		if p.Type == repPQPageDict {
			if dict != nil || p.Enc != repPQEncPlain && p.Enc != repPQEncPlainDict {
				return nil, fmt.Errorf("dictionary mode")
			}
			raw, e := pqPlain(codec, pay, int(p.Uncomp), nil)
			if e != nil {
				return nil, e
			}
			dict, e = plain2130(raw, n, phys)
			if e != nil {
				return nil, e
			}
			continue
		}
		if n > rows-len(out) {
			return nil, fmt.Errorf("too many physical rows")
		}
		var defs []byte
		var raw []byte
		if p.Type == repPQPageDataV2 {
			if p.RepLen != 0 || p.DefLen < 0 || int(p.DefLen) > len(pay) || p.DefLen > p.Uncomp {
				return nil, fmt.Errorf("v2 levels")
			}
			defs, raw = pay[:p.DefLen], pay[p.DefLen:]
			if p.IsComp && len(raw) > 0 {
				raw, e = pqPlain(codec, raw, int(p.Uncomp-p.DefLen), nil)
			} else if int64(len(raw)) != int64(p.Uncomp-p.DefLen) {
				return nil, fmt.Errorf("raw page size")
			}
		} else if p.Type == repPQPageData {
			raw, e = pqPlain(codec, pay, int(p.Uncomp), nil)
			// The exact verified fastparquet 2026.11.0 V1 writer appends
			// eight zero bytes to every data page. Do not accept arbitrary
			// trailing bytes or apply padding to dictionary/V2 pages.
			if e == nil && fpPadding {
				if len(raw) < 8 || !bytes.Equal(raw[len(raw)-8:], make([]byte, 8)) {
					return nil, fmt.Errorf("fastparquet V1 padding")
				}
				raw = raw[:len(raw)-8]
			}
			if e == nil && def > 0 {
				if p.DefEnc != repPQEncRLE || len(raw) < 4 {
					return nil, fmt.Errorf("v1 definitions")
				}
				w := int(binary.LittleEndian.Uint32(raw))
				if w < 0 || w > len(raw)-4 {
					return nil, fmt.Errorf("v1 definition bounds")
				}
				defs, raw = raw[4:4+w], raw[4+w:]
			}
		} else {
			return nil, fmt.Errorf("page type %d", p.Type)
		}
		if e != nil {
			return nil, e
		}
		var present []uint32
		have := n
		if def > 0 {
			present, e = hybrid2130(defs, 1, n)
			if e != nil {
				return nil, e
			}
			have = 0
			for _, x := range present {
				if x > 1 {
					return nil, fmt.Errorf("non-flat definition")
				}
				if x == 1 {
					have++
				}
			}
		}
		var values []cell2130
		if p.Enc == repPQEncPlain {
			values, e = plain2130(raw, have, phys)
			if e != nil {
				return nil, e
			}
		} else if repPQdictEnc(p.Enc) {
			if dict == nil {
				return nil, fmt.Errorf("missing dictionary")
			}
			if have == 0 {
				if len(raw) > 1 {
					return nil, fmt.Errorf("empty dictionary page trailing")
				}
			} else {
				if len(raw) < 1 {
					return nil, fmt.Errorf("dictionary width")
				}
				ids, e := hybrid2130(raw[1:], int(raw[0]), have)
				if e != nil {
					return nil, e
				}
				for _, i := range ids {
					if int(i) >= len(dict) {
						return nil, fmt.Errorf("dictionary ordinal")
					}
					values = append(values, dict[i])
				}
			}
		} else {
			return nil, fmt.Errorf("unexpected actual data encoding %d", p.Enc)
		}
		if def == 0 {
			out = append(out, values...)
		} else {
			at := 0
			for _, x := range present {
				if x == 0 {
					out = append(out, cell2130{})
				} else {
					out = append(out, values[at])
					at++
				}
			}
			if at != len(values) {
				return nil, fmt.Errorf("value count")
			}
		}
	}
	if len(out) != rows {
		return nil, fmt.Errorf("row count %d/%d", len(out), rows)
	}
	return out, nil
}
func frame2130(h hash.Hash, v cell2130) {
	if !v.present {
		h.Write([]byte{0})
		return
	}
	h.Write([]byte{1})
	var w [8]byte
	binary.LittleEndian.PutUint64(w[:], uint64(len(v.b)))
	h.Write(w[:])
	h.Write(v.b)
}
func TestBacklogNativeParquetReferenceRows2130(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	var rows []struct {
		Label, File, SHA256 string
		Rows                int
		RowSHA              string `json:"row_sha256"`
		Inline, Null        int
	}
	b, e := os.ReadFile("/tmp/zs-resume/studies/2130/expected.json")
	must(e)
	must(json.Unmarshal(b, &rows))
	count, inline, nulls := 0, 0, 0
	var totalAlloc uint64
	start := time.Now()
	for _, q := range rows {
		b, e := os.ReadFile(q.File)
		must(e)
		sh := sha256.Sum256(b)
		if hex.EncodeToString(sh[:]) != q.SHA256 {
			t.Fatal("exact actual Parquet file SHA", q.File)
		}
		runtime.GC()
		var m0, m1 runtime.MemStats
		runtime.ReadMemStats(&m0)
		read := func(off, n int64) ([]byte, error) {
			if off < 0 || n < 0 || off > int64(len(b))-n {
				return nil, fmt.Errorf("footer range")
			}
			return b[off : off+n], nil
		}
		m, e := pqReadMeta(int64(len(b)), read, 1000000)
		must(e)
		must(m.check())
		creator, _ := tcGet[[]byte](m.meta, 6)
		fpPadding := string(creator) == "fastparquet-python version 2026.11.0 (build 0)"
		if !fpPadding {
			t.Fatal("unexpected actual producer", string(creator))
		}
		if m.leaf != 4 || len(m.names) != 4 {
			t.Fatal("flat actual schema")
		}
		names := []string{"path", "offset", "size", "raw"}
		types := []int{repPQTByteArr, repPQTInt64, repPQTInt64, repPQTByteArr}
		defs := []int{1, 0, 0, 1}
		idx := make([]int, 4)
		for i, name := range names {
			x, ok := m.have[name]
			if !ok || x.leaves != 1 || x.to-x.from != 1 {
				t.Fatal("flat actual column", name)
			}
			p, _ := tcGet[int64](m.schema[x.from], 1)
			r, _ := tcGet[int64](m.schema[x.from], 3)
			if int(p) != types[i] || int(r) != defs[i] {
				t.Fatal("actual column type", name, p, r)
			}
			idx[i] = x.leaf
		}
		h := sha256.New()
		rn, iN, nN := 0, 0, 0
		for _, g := range m.groups {
			var c [4][]cell2130
			for i, j := range idx {
				x := g.cols[j]
				if x.values != g.rows {
					t.Fatal("flat row value count")
				}
				raw, e := read(x.off, x.size)
				must(e)
				c[i], e = flat2130(raw, x.codec, int(g.rows), types[i], defs[i], fpPadding)
				if e != nil {
					t.Fatalf("%s column=%s: %v", q.File, names[i], e)
				}
			}
			for j := 0; j < int(g.rows); j++ {
				if !c[1][j].present || !c[2][j].present {
					t.Fatal("required offset/size")
				}
				frame2130(h, c[0][j])
				var w [16]byte
				binary.LittleEndian.PutUint64(w[:], uint64(c[1][j].n))
				binary.LittleEndian.PutUint64(w[8:], uint64(c[2][j].n))
				h.Write(w[:])
				frame2130(h, c[3][j])
				if c[3][j].present {
					iN++
				}
				if !c[0][j].present && !c[3][j].present {
					nN++
				}
				rn++
			}
		}
		if rn != q.Rows || iN != q.Inline || nN != q.Null || hex.EncodeToString(h.Sum(nil)) != q.RowSHA {
			t.Fatalf("actual row identity %s rows=%d/%d inline=%d/%d null=%d/%d sha=%x want=%s", q.File, rn, q.Rows, iN, q.Inline, nN, q.Null, h.Sum(nil), q.RowSHA)
		}
		runtime.ReadMemStats(&m1)
		totalAlloc += m1.TotalAlloc - m0.TotalAlloc
		count += rn
		inline += iN
		nulls += nN
	}
	t.Logf("actual native flat Parquet reference decoded files=%d rows=%d inline=%d null/pad=%d all external expected row SHA exact wall=%v total-alloc=%d", len(rows), count, inline, nulls, time.Since(start), totalAlloc)
}
