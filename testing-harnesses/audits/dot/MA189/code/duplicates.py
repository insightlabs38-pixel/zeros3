from pathlib import Path
p=Path("work/zeros3.go")
s=p.read_text()
a=s.index("func buildLocIndexF(")
b=s.index("\n\tix := &locIndex",a)
s=s[:b]+'''
	if ma189Mode == 8 || ma189Mode == 10 {
		sample, repeats := 0, 0
		if ma189Mode == 10 && len(recs) >= 8192 {
			for k := 64; k < len(recs); k += 64 {
				sample++
				if recs[k-1].sum == recs[k].sum { repeats++ }
			}
		}
		if ma189Mode == 8 || (sample > 0 && repeats*16 >= sample) {
			return ma189CompactExact(recs, onClash, filter)
		}
	}
'''+s[b:]
b=s.index("\n// locGroupBits",a)
s=s[:b]+'''
// ma189CompactExact is a research-only alternative for duplicate-heavy indexes.
func ma189CompactExact(recs []locRec, onClash func(prim, rep *locRec), filter bool) *locIndex {
	keep, dups := 0, 0
	var primary *locRec
	for i := range recs {
		r := &recs[i]
		if primary == nil || primary.sum != r.sum {
			keep++
			primary = r
		} else if primary.logical() == r.logical() { dups++ }
	}
	pri := recs[:0]
	if cap(recs)-keep > keep/16+64 { pri = make([]locRec, 0, keep) }
	var dup []locRec
	if dups > 0 { dup = make([]locRec,0,dups) }
	for i := range recs {
		r := &recs[i]
		if len(pri) == 0 || pri[len(pri)-1].sum != r.sum { pri = append(pri,*r);continue }
		p := &pri[len(pri)-1]
		if p.logical() == r.logical() { dup = append(dup,*r) } else { onClash(p,r) }
	}
	return finishLocIndex(&locIndex{recs:pri,dups:dup},filter)
}
'''+s[b:]
p.write_text(s)
