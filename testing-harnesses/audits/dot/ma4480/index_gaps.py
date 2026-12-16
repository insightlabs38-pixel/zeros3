#!/usr/bin/env python3
from pathlib import Path
import sys
p=Path(sys.argv[1])
s=p.read_text()
def graft(old,new):
 global s
 assert s.count(old)==1,old
 s=s.replace(old,new)
graft('e.an = repPQNewAnalyzer(r, f, opt.Limits)', '''e.bloomGaps = repPQIndexBloomGaps(f, spans)
	e.an = repPQNewAnalyzer(r, f, opt.Limits)''')
graft('seen    map[repPQID]bool\n}', '''seen    map[repPQID]bool
	bloomGaps map[int64]repPQBloomGap
}''')
graft('if s.Kind == repPQSpanGap && s.Len > 64<<10 && s.Len <= 2<<20 {','if repPQBloomGapEligible(s) {')
graft('if cuts := e.repPQBloomGapCuts(s); len(cuts) > 2 {', 'if cuts := e.repPQBloomCutsFor(s); len(cuts) > 2 {')
a=s.index('func (e *repPQencoder) repPQBloomGapCuts')
b=s.index('\n\tif len(regions) < 2',a)
s=s[:a]+'''func repPQBloomGapEligible(s repPQSpan) bool {
	return s.Kind == repPQSpanGap && s.Len > 64<<10 && s.Len <= 2<<20
}

type repPQBloomGap struct {
	regions [][2]int64
	overfull bool
}

// repPQIndexBloomGaps routes each validated Bloom interval to its containing
// eligible gap. Gaps from Spans are ordered and disjoint. A single eligible
// gap uses the existing linear scan without building an extra index.
func repPQIndexBloomGaps(f *repPQFile, spans []repPQSpan) map[int64]repPQBloomGap {
	var first repPQSpan
	var gaps []repPQSpan
	for _, s := range spans {
		if !repPQBloomGapEligible(s) { continue }
		if first.Len == 0 { first=s; continue }
		if len(gaps)==0 { gaps=append(gaps,first) }
		gaps=append(gaps,s)
	}
	if len(gaps)==0 {return nil}
	m:=make(map[int64]repPQBloomGap)
	for _, rg:=range f.RowGroups{
		for _,ch:=range rg.Chunks{
			o,n:=ch.Bloom[0],ch.Bloom[1]
			if n<=0 {continue}
			j:=sort.Search(len(gaps),func(j int)bool{return gaps[j].Off+gaps[j].Len>o})
			if j==len(gaps){continue}
			g:=gaps[j]; d:=o-g.Off
			if o<g.Off || n>g.Len-d{continue}
			v:=m[g.Off]
			if v.overfull {continue}
			if len(v.regions)==128 {v.regions=nil;v.overfull=true} else {
				v.regions=append(v.regions,[2]int64{d,d+n})
			}
			m[g.Off]=v
		}
	}
	return m
}

func (e *repPQencoder) repPQBloomCutsFor(s repPQSpan) []int64 {
	if e.bloomGaps!=nil {
		v:=e.bloomGaps[s.Off]
		if v.overfull{return nil}
		return repPQBloomCuts(s,v.regions)
	}
	return e.repPQBloomGapCuts(s)
}

func (e *repPQencoder) repPQBloomGapCuts(s repPQSpan) []int64 {
	var regions [][2]int64
	end := s.Off + s.Len
	for _, rg := range e.f.RowGroups {
		for _, ch := range rg.Chunks {
			o, n := ch.Bloom[0], ch.Bloom[1]
			if n > 0 && o >= s.Off && o < end && n <= end-o {
				regions = append(regions, [2]int64{o - s.Off, o - s.Off + n})
				if len(regions) > 128 {
					return nil
				}
			}
		}
	}
	return repPQBloomCuts(s,regions)
}

func repPQBloomCuts(s repPQSpan,regions [][2]int64) []int64 {
	// Only enable for a genuinely metadata-heavy gap with at least two
	// complete, disjoint validated Bloom byte ranges.
'''+s[b:]
# A caller should not accidentally retain or mutate the indexed regions while
# computing cuts. The producer uses each gap once, but a second check can
# safely recompute the identical boundaries from the same immutable index.
s=s.replace('compact := regions[:0]', 'compact := make([][2]int64, 0, len(regions))',1)
p.write_text(s)
