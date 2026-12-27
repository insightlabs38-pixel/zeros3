package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"runtime"
	"testing"
	"time"
)

type run2150 struct {
	id uint32
	n  int
}
type page2150 struct {
	rows, have int
	def        []uint64
	ints       []byte
	vals       []cell2130
	dict       []cell2130
	runs       []run2150
	dictionary bool
}
type column2150 struct {
	pages                    []page2150
	p, row, value, run, used int
}

func (c *column2150) next() (cell2130, error) {
	for c.p < len(c.pages) && c.row == c.pages[c.p].rows {
		c.p++
		c.row = 0
		c.value = 0
		c.run = 0
		c.used = 0
	}
	if c.p >= len(c.pages) {
		return cell2130{}, fmt.Errorf("compact end")
	}
	p := &c.pages[c.p]
	pos := c.row
	c.row++
	if p.def != nil && p.def[pos/64]&(uint64(1)<<uint(pos%64)) == 0 {
		return cell2130{}, nil
	}
	if c.value >= p.have {
		return cell2130{}, fmt.Errorf("compact value count")
	}
	var x cell2130
	if p.ints != nil {
		x = cell2130{present: true, n: int64(binary.LittleEndian.Uint64(p.ints[c.value*8:]))}
	} else if p.dictionary {
		if c.run >= len(p.runs) {
			return cell2130{}, fmt.Errorf("compact dictionary run")
		}
		r := p.runs[c.run]
		x = p.dict[r.id]
		c.used++
		if c.used == r.n {
			c.run++
			c.used = 0
		}
	} else {
		x = p.vals[c.value]
	}
	c.value++
	return x, nil
}
func compact2150(b []byte, codec int64, rows, phys, def int, fpPadding bool) (column2150, error) {
	var out column2150
	var dict []cell2130
	seen := 0
	bad := func(format string, args ...any) (column2150, error) { return column2150{}, fmt.Errorf(format, args...) }
	for len(b) > 0 {
		p, e := repPQParsePageHeader(b, repPQLimits{})
		if e != nil {
			return out, e
		}
		if p.HdrLen < 0 || p.Comp < 0 || p.Uncomp < 0 || p.HdrLen > len(b) || int(p.Comp) > len(b)-p.HdrLen {
			return bad("page bounds")
		}
		pay := b[p.HdrLen : p.HdrLen+int(p.Comp)]
		b = b[p.HdrLen+int(p.Comp):]
		if p.Type == repPQPageIndex {
			continue
		}
		if p.NumValues < 0 {
			return bad("page count")
		}
		n := int(p.NumValues)
		if p.Type == repPQPageDict {
			if dict != nil || p.Enc != repPQEncPlain && p.Enc != repPQEncPlainDict {
				return bad("dictionary")
			}
			raw, e := pqPlain(codec, pay, int(p.Uncomp), nil)
			if e != nil {
				return out, e
			}
			dict, e = plain2130(raw, n, phys)
			if e != nil {
				return out, e
			}
			continue
		}
		if n > rows-seen {
			return bad("row count")
		}
		var defs, raw []byte
		if p.Type == repPQPageDataV2 {
			if p.RepLen != 0 || p.DefLen < 0 || int(p.DefLen) > len(pay) || p.DefLen > p.Uncomp {
				return bad("v2 levels")
			}
			defs, raw = pay[:p.DefLen], pay[p.DefLen:]
			if p.IsComp && len(raw) > 0 {
				raw, e = pqPlain(codec, raw, int(p.Uncomp-p.DefLen), nil)
			} else if int64(len(raw)) != int64(p.Uncomp-p.DefLen) {
				return bad("v2 raw size")
			}
		} else if p.Type == repPQPageData {
			raw, e = pqPlain(codec, pay, int(p.Uncomp), nil)
			if e == nil && fpPadding {
				if len(raw) < 8 || !bytes.Equal(raw[len(raw)-8:], make([]byte, 8)) {
					return bad("v1 producer padding")
				}
				raw = raw[:len(raw)-8]
			}
			if e == nil && def > 0 {
				if p.DefEnc != repPQEncRLE || len(raw) < 4 {
					return bad("v1 defs")
				}
				w := int(binary.LittleEndian.Uint32(raw))
				if w < 0 || w > len(raw)-4 {
					return bad("def bounds")
				}
				defs, raw = raw[4:4+w], raw[4+w:]
			}
		} else {
			return bad("page type")
		}
		if e != nil {
			return out, e
		}
		q := page2150{rows: n, have: n}
		if def > 0 {
			q.def = make([]uint64, (n+63)/64)
			q.have = 0
			pos := 0
			set := func(x uint32, k int) error {
				if x > 1 || k < 0 || k > n-pos {
					return fmt.Errorf("flat def run")
				}
				if x == 0 {
					pos += k
					return nil
				}
				q.have += k
				for k > 0 {
					in := pos % 64
					take := min(k, 64-in)
					mask := uint64(1)<<uint(take) - 1
					if take == 64 {
						mask = ^uint64(0)
					}
					q.def[pos/64] |= mask << uint(in)
					pos += take
					k -= take
				}
				return nil
			}
			e = pqRuns(defs, 1, n, set, func(xs []uint32) error {
				for _, x := range xs {
					if e := set(x, 1); e != nil {
						return e
					}
				}
				return nil
			})
			if e != nil {
				return out, e
			}
			if pos != n {
				return bad("def row count")
			}
		}
		if p.Enc == repPQEncPlain {
			if phys == repPQTInt64 {
				if q.have > len(raw)/8 || len(raw) != q.have*8 {
					return bad("plain integer count")
				}
				q.ints = raw
			} else {
				q.vals, e = plain2130(raw, q.have, phys)
				if e != nil {
					return out, e
				}
			}
		} else if repPQdictEnc(p.Enc) {
			if dict == nil {
				return bad("missing dict")
			}
			q.dictionary = true
			q.dict = dict
			if q.have == 0 {
				if len(raw) > 1 {
					return bad("empty dict trailing")
				}
			} else {
				if len(raw) < 1 {
					return bad("dict width")
				}
				pos := 0
				add := func(x uint32, n int) error {
					if int(x) >= len(dict) || n < 0 || n > q.have-pos {
						return fmt.Errorf("dict run")
					}
					if n == 0 {
						return nil
					}
					pos += n
					if L := len(q.runs); L > 0 && q.runs[L-1].id == x {
						q.runs[L-1].n += n
					} else {
						q.runs = append(q.runs, run2150{x, n})
					}
					return nil
				}
				e = pqRuns(raw[1:], int(raw[0]), q.have, add, func(xs []uint32) error {
					for _, x := range xs {
						if e := add(x, 1); e != nil {
							return e
						}
					}
					return nil
				})
				if e != nil {
					return out, e
				}
				if pos != q.have {
					return bad("dict count")
				}
			}
		} else {
			return bad("encoding %d", p.Enc)
		}
		out.pages = append(out.pages, q)
		seen += n
	}
	if seen != rows {
		return bad("row count")
	}
	return out, nil
}
func TestBacklogCompactNativeParquetRows2150(t *testing.T) {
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
	for pair := 0; pair < 3; pair++ {
		for step := 0; step < 2; step++ {
			compact := (pair+step)%2 != 0
			runtime.GC()
			var m0, m1 runtime.MemStats
			runtime.ReadMemStats(&m0)
			start := time.Now()
			count, inline, nulls := 0, 0, 0
			for _, q := range rows {
				b, e := os.ReadFile(q.File)
				must(e)
				sh := sha256.Sum256(b)
				if hex.EncodeToString(sh[:]) != q.SHA256 {
					t.Fatal("exact actual product file")
				}
				read := func(off, n int64) ([]byte, error) {
					if off < 0 || n < 0 || off > int64(len(b))-n {
						return nil, fmt.Errorf("range")
					}
					return b[off : off+n], nil
				}
				m, e := pqReadMeta(int64(len(b)), read, 1000000)
				must(e)
				must(m.check())
				creator, _ := tcGet[[]byte](m.meta, 6)
				if string(creator) != "fastparquet-python version 2026.11.0 (build 0)" {
					t.Fatal("writer exact")
				}
				names := []string{"path", "offset", "size", "raw"}
				types := []int{repPQTByteArr, repPQTInt64, repPQTInt64, repPQTByteArr}
				defs := []int{1, 0, 0, 1}
				idx := make([]int, 4)
				if m.leaf != 4 || len(m.names) != 4 {
					t.Fatal("flat schema")
				}
				for i, name := range names {
					x, ok := m.have[name]
					if !ok || x.leaves != 1 || x.to-x.from != 1 {
						t.Fatal("schema")
					}
					p, _ := tcGet[int64](m.schema[x.from], 1)
					r, _ := tcGet[int64](m.schema[x.from], 3)
					if int(p) != types[i] || int(r) != defs[i] {
						t.Fatal("type")
					}
					idx[i] = x.leaf
				}
				h := sha256.New()
				rn, iN, nN := 0, 0, 0
				for _, g := range m.groups {
					var flat [4][]cell2130
					var c [4]column2150
					for i, j := range idx {
						x := g.cols[j]
						if x.values != g.rows {
							t.Fatal("row values")
						}
						raw, e := read(x.off, x.size)
						must(e)
						if compact {
							c[i], e = compact2150(raw, x.codec, int(g.rows), types[i], defs[i], true)
						} else {
							flat[i], e = flat2130(raw, x.codec, int(g.rows), types[i], defs[i], true)
						}
						if e != nil {
							t.Fatalf("%s %s %v", q.File, names[i], e)
						}
					}
					for j := 0; j < int(g.rows); j++ {
						var v [4]cell2130
						for k := range 4 {
							if compact {
								v[k], e = c[k].next()
								must(e)
							} else {
								v[k] = flat[k][j]
							}
						}
						if !v[1].present || !v[2].present {
							t.Fatal("required null")
						}
						frame2130(h, v[0])
						var w [16]byte
						binary.LittleEndian.PutUint64(w[:], uint64(v[1].n))
						binary.LittleEndian.PutUint64(w[8:], uint64(v[2].n))
						h.Write(w[:])
						frame2130(h, v[3])
						if v[3].present {
							iN++
						}
						if !v[0].present && !v[3].present {
							nN++
						}
						rn++
					}
				}
				if rn != q.Rows || iN != q.Inline || nN != q.Null || hex.EncodeToString(h.Sum(nil)) != q.RowSHA {
					t.Fatal("exact actual producer rows", q.File)
				}
				count += rn
				inline += iN
				nulls += nN
			}
			runtime.ReadMemStats(&m1)
			t.Logf("actual complete Parquet products pair=%d compact=%t files=%d rows=%d inline=%d null/pad=%d total-alloc=%d wall=%d", pair, compact, len(rows), count, inline, nulls, m1.TotalAlloc-m0.TotalAlloc, time.Since(start).Nanoseconds())
		}
	}
}
