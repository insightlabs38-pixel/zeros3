package main

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"math"
	"sort"
)

func tabixBuffer4113(mode, limit int) int {
	if mode == 0 {
		return min(limit, 65536)
	}
	return 65536
}
func tabixLine4113(r *bufio.Reader, maxLine, mode int) ([]byte, error) {
	if mode < 2 {
		return tabixBEDLine(r, maxLine)
	}
	p, e := r.ReadSlice('\n')
	if len(p) > maxLine {
		return nil, fmt.Errorf("Tabix BED: row bound")
	}
	if e != bufio.ErrBufferFull {
		if e == io.EOF && len(p) > 0 {
			return p, nil
		}
		return p, e
	}
	out := append([]byte(nil), p...)
	for {
		p, e := r.ReadSlice('\n')
		if len(p) > maxLine-len(out) {
			return nil, fmt.Errorf("Tabix BED: row bound")
		}
		out = append(out, p...)
		if e == bufio.ErrBufferFull {
			continue
		}
		if e == io.EOF && len(out) > 0 {
			return out, nil
		}
		return out, e
	}
}
func (s *Store) auditOpenTabix4113(ctx context.Context, id string, gen uint64, dataPath, indexPath string, root [32]byte, lim TabixBEDLimits, mode int) (v *TabixBEDView, err error) {
	if gen == 0 || root == ([32]byte{}) || lim.SourceDecodedBytes <= 0 || lim.IndexDecodedBytes <= 0 || lim.BGZFIndexBytes <= 0 || lim.IndexEntries <= 0 || lim.LineBytes <= 0 {
		return nil, fmt.Errorf("Tabix BED: explicit identity and bounds")
	}
	data, e := s.FileTreeOpenBGZF(ctx, id, gen, dataPath, lim.BGZFIndexBytes)
	if e != nil {
		return nil, e
	}
	defer func() {
		if err != nil {
			data.Close()
		}
	}()
	if data.tree.root.Commitment() != root || data.Size() > lim.SourceDecodedBytes {
		return nil, fmt.Errorf("Tabix BED: source root or bound")
	}
	idx, e := s.FileTreeOpenBGZF(ctx, id, gen, indexPath, lim.BGZFIndexBytes)
	if e != nil {
		return nil, e
	}
	defer idx.Close()
	if idx.tree.root.Commitment() != root || idx.Size() > lim.IndexDecodedBytes || idx.Size() > int64(math.MaxInt) {
		return nil, fmt.Errorf("Tabix BED: index root or bound")
	}
	ib, e := io.ReadAll(io.NewSectionReader(idx, 0, idx.Size()))
	if e != nil {
		return nil, e
	}
	refs, boundaries, e := tabixBEDIndex(ib, data, lim.IndexEntries)
	if e != nil {
		return nil, e
	}
	r := bufio.NewReaderSize(io.NewSectionReader(data, 0, data.Size()), tabixBuffer4113(mode, lim.LineBytes))
	var pos int64
	lastRef := -1
	var prev int64
	for {
		if e = ctx.Err(); e != nil {
			return nil, e
		}
		if _, ok := boundaries[pos]; ok {
			boundaries[pos] = true
		}
		line, e := tabixLine4113(r, lim.LineBytes, mode)
		if e == io.EOF {
			break
		}
		if e != nil {
			return nil, e
		}
		end := pos + int64(len(line))
		name, a, z, ignore, e := tabixBEDParse(line)
		if e != nil {
			return nil, e
		}
		if !ignore {
			x, ok := refs[name]
			if !ok || x.ordinal < lastRef || x.ordinal == lastRef && a < prev {
				return nil, fmt.Errorf("Tabix BED: source reference or order")
			}
			lastRef = x.ordinal
			prev = a
			covered := false
			for _, g := range [][2]uint{{14, 4681}, {17, 585}, {20, 73}, {23, 9}, {26, 1}, {29, 0}} {
				if a>>g[0] != (z-1)>>g[0] {
					continue
				}
				bin := int(g[1]) + int(a>>g[0])
				if g[0] == 29 {
					bin = 0
				}
				spans := x.bins[bin]
				k := sort.Search(len(spans), func(i int) bool { return spans[i].hi > pos })
				if k < len(spans) && spans[k].lo <= pos && spans[k].hi >= end {
					covered = true
					break
				}
			}
			if !covered {
				return nil, fmt.Errorf("Tabix BED: source row not covered")
			}
			for j := int(a >> 14); j <= int((z-1)>>14) && j < len(x.linear); j++ {
				if x.linear[j] > pos {
					return nil, fmt.Errorf("Tabix BED: linear window excludes source row")
				}
			}
		}
		pos = end
	}
	if pos != data.Size() {
		return nil, fmt.Errorf("Tabix BED: source length")
	}
	for _, ok := range boundaries {
		if !ok {
			return nil, fmt.Errorf("Tabix BED: index offset not on row boundary")
		}
	}
	return &TabixBEDView{data: data, refs: refs, root: root, sourceSHA: data.CompressedSHA256(), indexSHA: idx.CompressedSHA256(), lineBytes: lim.LineBytes}, nil
}
func (v *TabixBEDView) auditQueryTabix4113(ctx context.Context, name string, a, z, maxScan, maxOutput int64, mode int) (out TabixBEDResult, err error) {
	fail := func(s string) (TabixBEDResult, error) { return TabixBEDResult{}, fmt.Errorf("Tabix BED: %s", s) }
	if a < 0 || z <= a || z > 1<<29 || maxScan <= 0 || maxOutput <= 0 {
		return fail("query bounds")
	}
	x, ok := v.refs[name]
	if !ok {
		return fail("unknown reference")
	}
	lower := int64(0)
	if k := int(a >> 14); k < len(x.linear) {
		lower = x.linear[k]
	}
	var spans []tabixBEDSpan
	add := func(k int) {
		for _, r := range x.bins[k] {
			if r.hi > lower {
				spans = append(spans, tabixBEDSpan{max(r.lo, lower), r.hi})
			}
		}
	}
	add(0)
	for _, k := range [][2]uint{{26, 1}, {23, 9}, {20, 73}, {17, 585}, {14, 4681}} {
		for j := int(k[1]) + int(a>>k[0]); j <= int(k[1])+int((z-1)>>k[0]); j++ {
			add(j)
		}
	}
	spans = tabixBEDMerge(spans)
	var total int64
	for _, s := range spans {
		if s.hi-s.lo > maxScan-total {
			return fail("candidate decoded byte bound")
		}
		total += s.hi - s.lo
	}
	var b []byte
	var rows int64
	for _, s := range spans {
		r := bufio.NewReaderSize(io.NewSectionReader(v.data, s.lo, s.hi-s.lo), tabixBuffer4113(mode, v.lineBytes))
		for {
			if e := ctx.Err(); e != nil {
				return out, e
			}
			line, e := tabixLine4113(r, v.lineBytes, mode)
			if e == io.EOF {
				break
			}
			if e != nil {
				return out, e
			}
			c, lo, hi, ignore, e := tabixBEDParse(line)
			if e != nil {
				return out, e
			}
			if !ignore && c == name && lo < z && hi > a {
				if int64(len(line)) > maxOutput-int64(len(b)) {
					return fail("output byte bound")
				}
				b = append(b, line...)
				rows++
			}
		}
	}
	if e := ctx.Err(); e != nil {
		return out, e
	}
	return TabixBEDResult{Bytes: b, Rows: rows, CandidateDecodedBytes: total, SourceSHA: v.sourceSHA, IndexSHA: v.indexSHA, Root: v.root}, nil
}
