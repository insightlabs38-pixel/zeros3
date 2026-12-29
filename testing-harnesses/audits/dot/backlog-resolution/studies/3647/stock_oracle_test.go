package main

import "sort"

func (f *repPQFile) stockSpans3640() ([]repPQSpan, error) {
	var cs []*repPQChunk
	for gi := range f.RowGroups {
		for ci := range f.RowGroups[gi].Chunks {
			cs = append(cs, &f.RowGroups[gi].Chunks[ci])
		}
	}
	sort.SliceStable(cs, func(i, j int) bool { return cs[i].Start < cs[j].Start })
	out := []repPQSpan{{0, 4, repPQSpanMagic, nil}}
	pos := int64(4)
	for _, c := range cs {
		if c.TotalComp == 0 {
			continue
		}
		if c.Start < pos {
			return nil, repPQunsupported("column chunks overlap at offset %d", c.Start)
		}
		if c.Start > pos {
			out = append(out, repPQSpan{pos, c.Start - pos, repPQSpanGap, nil})
		}
		out = append(out, repPQSpan{c.Start, c.TotalComp, repPQSpanChunk, c})
		pos = c.End
	}
	if pos > f.FooterOff {
		return nil, repPQcorrupt("chunks run into the footer")
	}
	if pos < f.FooterOff {
		out = append(out, repPQSpan{pos, f.FooterOff - pos, repPQSpanGap, nil})
	}
	out = append(out, repPQSpan{f.FooterOff, f.Size - f.FooterOff, repPQSpanFooter, nil})
	return out, nil
}
