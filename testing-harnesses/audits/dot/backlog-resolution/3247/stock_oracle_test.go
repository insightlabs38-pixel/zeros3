package main

import (
	"encoding/binary"
	"fmt"
	"io"
	"math"
	"slices"
	"sort"
)

type pqField3247 struct {
	id  int16
	t   repTCType
	raw []byte
}
type pqFields3247 []pqField3247

func pqReadFields3247(r *repTCReader) (pqFields3247, error) {
	var out pqFields3247
	seen := map[int16]bool{}
	e := r.Struct(func(id int16, t repTCType) error {
		if id <= 0 || seen[id] {
			return fmt.Errorf("Parquet duplicate/invalid field")
		}
		seen[id] = true
		at := r.Pos()
		if e := r.Skip(t); e != nil {
			return e
		}
		out = append(out, pqField3247{id, t, r.b[at:r.Pos()]})
		return nil
	})
	return out, e
}
func pqParseFields3247(b []byte, l repTCLimits) (pqFields3247, error) {
	r := repTCNewReader(b, l)
	p, e := pqReadFields3247(r)
	if e != nil || r.Remaining() != 0 {
		return nil, fmt.Errorf("Parquet struct extent: %v", e)
	}
	return p, nil
}
func (p pqFields3247) get(id int16) *pqField3247 {
	for i := range p {
		if p[i].id == id {
			return &p[i]
		}
	}
	return nil
}
func (p pqFields3247) only(max int16) bool {
	for _, q := range p {
		if q.id > max {
			return false
		}
	}
	return true
}
func (p pqFields3247) num(id int16) (int64, error) {
	f := p.get(id)
	if f == nil || f.t < repTCI16 || f.t > repTCI64 {
		return 0, fmt.Errorf("Parquet integer field %d", id)
	}
	r := repTCNewReader(f.raw, repTCLimits{})
	n, e := r.I64()
	if e != nil || r.Remaining() != 0 {
		return 0, fmt.Errorf("Parquet integer extent")
	}
	return n, nil
}
func (p pqFields3247) set(id int16, v int64) error {
	f := p.get(id)
	if f == nil || f.t < repTCI16 || f.t > repTCI64 || f.t == repTCI16 && (v < math.MinInt16 || v > math.MaxInt16) || f.t == repTCI32 && (v < math.MinInt32 || v > math.MaxInt32) {
		return fmt.Errorf("Parquet set integer %d", id)
	}
	f.raw = binary.AppendVarint(nil, v)
	return nil
}
func (p pqFields3247) marshal() []byte {
	var out []byte
	var last int16
	for _, f := range p {
		d := int(f.id) - int(last)
		if d > 0 && d <= 15 {
			out = append(out, byte(d<<4)|byte(f.t))
		} else {
			out = append(out, byte(f.t))
			out = binary.AppendVarint(out, int64(f.id))
		}
		out = append(out, f.raw...)
		last = f.id
	}
	return append(out, 0)
}
func (p pqFields3247) sub(id int16, l repTCLimits) (pqFields3247, error) {
	f := p.get(id)
	if f == nil || f.t != repTCStruct {
		return nil, fmt.Errorf("Parquet struct field %d", id)
	}
	return pqParseFields3247(f.raw, l)
}
func (p pqFields3247) list(id int16, l repTCLimits) ([]pqFields3247, error) {
	f := p.get(id)
	if f == nil || f.t != repTCList {
		return nil, fmt.Errorf("Parquet list field %d", id)
	}
	r := repTCNewReader(f.raw, l)
	t, n, e := r.ListHeader()
	if e != nil || t != repTCStruct || n > r.Remaining() {
		return nil, fmt.Errorf("Parquet struct list")
	}
	out := make([]pqFields3247, 0, n)
	for i := 0; i < n; i++ {
		q, e := pqReadFields3247(r)
		if e != nil {
			return nil, e
		}
		out = append(out, q)
	}
	if r.Remaining() != 0 {
		return nil, fmt.Errorf("Parquet list extent")
	}
	return out, nil
}
func (p pqFields3247) setList(id int16, rows []pqFields3247) error {
	f := p.get(id)
	if f == nil || f.t != repTCList {
		return fmt.Errorf("Parquet list field")
	}
	n := len(rows)
	b := []byte{byte(min(n, 15)<<4) | byte(repTCStruct)}
	if n >= 15 {
		b = binary.AppendUvarint(b, uint64(n))
	}
	for _, q := range rows {
		b = append(b, q.marshal()...)
	}
	f.raw = b
	return nil
}
func (p pqFields3247) str(id int16) (string, error) {
	f := p.get(id)
	if f == nil || f.t != repTCBinary {
		return "", fmt.Errorf("Parquet binary field")
	}
	r := repTCNewReader(f.raw, repTCLimits{})
	v, e := r.Binary()
	if e != nil || r.Remaining() != 0 {
		return "", fmt.Errorf("Parquet binary extent")
	}
	return string(v), nil
}

type pqProjectPart3247 struct {
	off, n int64
	data   []byte
}
type pqProjectPlan3247 struct {
	parts                                []pqProjectPart3247
	size, rows, pageBytes, metadataRead  int64
	chunks, offsetIndexes, columnIndexes int
}
type pqProjectRead3247 struct {
	r    io.ReaderAt
	left int64
}

func (r *pqProjectRead3247) ReadAt(p []byte, off int64) (int, error) {
	if int64(len(p)) > r.left {
		return 0, fmt.Errorf("Parquet projection metadata budget")
	}
	r.left -= int64(len(p))
	return r.r.ReadAt(p, off)
}
func pqProject3247(r io.ReaderAt, size int64, selected []int, lim repPQLimits, maxMeta, maxOut int64, maxPages int) (pqProjectPlan3247, error) {
	var out pqProjectPlan3247
	fail := func(e error) (pqProjectPlan3247, error) { return pqProjectPlan3247{}, e }
	if maxMeta <= 0 || maxOut < 12 || maxPages <= 0 {
		return fail(fmt.Errorf("Parquet projection budget"))
	}
	rd := &pqProjectRead3247{r, maxMeta}
	f, e := repPQOpen(rd, size, lim)
	if e != nil {
		return fail(e)
	}
	raw, e := pqParseFields3247(f.Raw, f.lim.Thrift)
	if e != nil || !raw.only(9) || raw.get(8) != nil || raw.get(9) != nil {
		return fail(fmt.Errorf("Parquet footer projection profile"))
	}
	if raw.get(5) != nil {
		kv, e := raw.list(5, f.lim.Thrift)
		if e != nil {
			return fail(e)
		}
		for _, q := range kv {
			k, e := q.str(1)
			if e != nil {
				return fail(e)
			}
			if k == "pandas" || k == "geo" {
				return fail(fmt.Errorf("Parquet file-wide metadata projection policy"))
			}
		}
	}
	groups, e := raw.list(4, f.lim.Thrift)
	if e != nil || len(groups) != len(f.RowGroups) {
		return fail(fmt.Errorf("Parquet projection rowgroups"))
	}
	add := func(off, n int64, data []byte) error {
		if n < 0 || n > maxOut-out.size {
			return fmt.Errorf("Parquet projection output budget")
		}
		if n == 0 {
			return nil
		}
		if data == nil && len(out.parts) > 0 {
			last := &out.parts[len(out.parts)-1]
			if last.data == nil && last.off+last.n == off {
				last.n += n
				out.size += n
				return nil
			}
		}
		out.parts = append(out.parts, pqProjectPart3247{off, n, data})
		out.size += n
		return nil
	}
	if e = add(0, 4, []byte("PAR1")); e != nil {
		return fail(e)
	}
	type index struct {
		g, c                      int
		kind                      int16
		oldOff, oldN, delta, rows int64
		pages                     map[int64]int64
	}
	var indexes []index
	var physical [][2]int64
	var projected []pqFields3247
	var colsByGroup [][]pqFields3247
	used := map[int]bool{}
	for i, gi := range selected {
		if gi < 0 || gi >= len(groups) || used[gi] {
			return fail(fmt.Errorf("Parquet rowgroup selection"))
		}
		used[gi] = true
		g := groups[gi]
		if !g.only(7) {
			return fail(fmt.Errorf("Parquet rowgroup profile"))
		}
		rg := f.RowGroups[gi]
		cols, e := g.list(1, f.lim.Thrift)
		if e != nil || len(cols) != len(rg.Chunks) {
			return fail(fmt.Errorf("Parquet projection columns"))
		}
		first := out.size
		for ci, c := range cols {
			if !c.only(9) || c.get(8) != nil || c.get(9) != nil {
				return fail(fmt.Errorf("Parquet encrypted/unknown column"))
			}
			if c.get(1) != nil {
				path, e := c.str(1)
				if e != nil || path != "" {
					return fail(fmt.Errorf("Parquet external column"))
				}
			}
			md, e := c.sub(3, f.lim.Thrift)
			if e != nil || !md.only(17) || md.get(14) != nil || md.get(15) != nil {
				return fail(fmt.Errorf("Parquet unsupported bloom/column metadata"))
			}
			q := rg.Chunks[ci]
			if q.Start < 4 || q.End > f.FooterOff || q.End-q.Start != q.TotalComp {
				return fail(fmt.Errorf("Parquet chunk projection extent"))
			}
			pages := map[int64]int64{}
			e = f.Pages(rd, &q, func(pg *repPQPage, _ []byte) error {
				if maxPages <= 0 {
					return fmt.Errorf("Parquet projection page budget")
				}
				maxPages--
				if pg.Type == repPQPageData || pg.Type == repPQPageDataV2 {
					pages[pg.Off] = pg.End() - pg.Off
				}
				return nil
			})
			if e != nil {
				return fail(e)
			}
			physical = append(physical, [2]int64{q.Start, q.End})
			delta := out.size - q.Start
			if e = add(q.Start, q.TotalComp, nil); e != nil {
				return fail(e)
			}
			out.chunks++
			out.pageBytes += q.TotalComp
			for _, k := range []int16{9, 10, 11} {
				if md.get(k) != nil {
					v, e := md.num(k)
					if e != nil || v < q.Start || v >= q.End {
						return fail(fmt.Errorf("Parquet page offset"))
					}
					if e = md.set(k, v+delta); e != nil {
						return fail(e)
					}
				}
			}
			if e = c.set(2, 0); e != nil {
				return fail(e)
			}
			c.get(3).raw = md.marshal()
			for _, k := range []int16{4, 6} {
				a, b := c.get(k), c.get(k+1)
				if (a == nil) != (b == nil) {
					return fail(fmt.Errorf("Parquet index pair"))
				}
				if a != nil {
					off, e := c.num(k)
					if e != nil {
						return fail(e)
					}
					n, e := c.num(k + 1)
					if e != nil || off < 4 || n <= 0 || off > f.FooterOff || n > f.FooterOff-off {
						return fail(fmt.Errorf("Parquet index extent"))
					}
					physical = append(physical, [2]int64{off, off + n})
					indexes = append(indexes, index{i, ci, k, off, n, delta, rg.NumRows, pages})
				}
			}
		}
		if g.get(5) != nil {
			if e = g.set(5, first); e != nil {
				return fail(e)
			}
		}
		if g.get(7) != nil {
			if i > math.MaxInt16 {
				g = slices.DeleteFunc(g, func(x pqField3247) bool { return x.id == 7 })
			} else if e = g.set(7, int64(i)); e != nil {
				return fail(e)
			}
		}
		if rg.NumRows < 0 || rg.NumRows > math.MaxInt64-out.rows {
			return fail(fmt.Errorf("Parquet rows overflow"))
		}
		out.rows += rg.NumRows
		projected = append(projected, g)
		colsByGroup = append(colsByGroup, cols)
	}
	sort.Slice(physical, func(i, j int) bool { return physical[i][0] < physical[j][0] })
	for i := 1; i < len(physical); i++ {
		if physical[i][0] < physical[i-1][1] {
			return fail(fmt.Errorf("Parquet overlapping projected source extents"))
		}
	}
	for _, x := range indexes {
		c := colsByGroup[x.g][x.c]
		off := out.size
		nn := x.oldN
		if x.kind == 4 {
			if x.oldN > int64(math.MaxInt) || x.oldN > rd.left {
				return fail(fmt.Errorf("Parquet offset index budget"))
			}
			b := make([]byte, int(x.oldN))
			if e = repPQreadFull(rd, b, x.oldOff); e != nil {
				return fail(e)
			}
			q, e := pqParseFields3247(b, f.lim.Thrift)
			if e != nil || !q.only(2) {
				return fail(fmt.Errorf("Parquet offset index profile"))
			}
			rows, e := q.list(1, f.lim.Thrift)
			if e != nil {
				return fail(e)
			}
			var prev int64 = -1
			for _, z := range rows {
				if !z.only(3) {
					return fail(fmt.Errorf("Parquet page location profile"))
				}
				old, e := z.num(1)
				if e != nil {
					return fail(e)
				}
				n, e := z.num(2)
				if e != nil || x.pages[old] != n || n <= 0 {
					return fail(fmt.Errorf("Parquet page location extent"))
				}
				row, e := z.num(3)
				if e != nil || row <= prev || row < 0 || row >= x.rows {
					return fail(fmt.Errorf("Parquet page location row order"))
				}
				prev = row
				if e = z.set(1, old+x.delta); e != nil {
					return fail(e)
				}
			}
			if e = q.setList(1, rows); e != nil {
				return fail(e)
			}
			b = q.marshal()
			nn = int64(len(b))
			if e = add(0, nn, b); e != nil {
				return fail(e)
			}
			out.offsetIndexes++
		} else {
			if e = add(x.oldOff, x.oldN, nil); e != nil {
				return fail(e)
			}
			out.columnIndexes++
		}
		if e = c.set(x.kind, off); e != nil {
			return fail(e)
		}
		if e = c.set(x.kind+1, nn); e != nil {
			return fail(e)
		}
	}
	for i, g := range projected {
		if e = g.setList(1, colsByGroup[i]); e != nil {
			return fail(e)
		}
	}
	if e = raw.set(3, out.rows); e != nil {
		return fail(e)
	}
	if e = raw.setList(4, projected); e != nil {
		return fail(e)
	}
	foot := raw.marshal()
	if uint64(len(foot)) > math.MaxUint32 {
		return fail(fmt.Errorf("Parquet footer output extent"))
	}
	foot = binary.LittleEndian.AppendUint32(foot, uint32(len(foot)))
	foot = append(foot, []byte("PAR1")...)
	if e = add(0, int64(len(foot)), foot); e != nil {
		return fail(e)
	}
	out.metadataRead = maxMeta - rd.left
	return out, nil
}
