from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index('func consolidateSmallPacks(');b=s.index('\n}\n',a)+3
v=s[a:b]
old=v.replace('func consolidateSmallPacks(','func ma2720StockConsolidate(')
other=Path(sys.argv[3]).read_text()
i=other.index('func consolidateSmallPacks(');j=other.index('\n}\n',i)+3
indices=other[i:j].replace('func consolidateSmallPacks(','func ma2723IndexConsolidate(')
Path(sys.argv[4]).write_text('package main\n\nimport("maps";"slices")\n\n'+old+'\n\n'+indices)
new='''func consolidateSmallPacks(us, sel []packUsage, below int64, minCount int, res *RepackResult) []packUsage {
	// Count every small live pack, including those already selected.
	// tier is a uint8; index by tier to preserve its stable ordering.
	var count [256]int
	for i := range us {
		u := &us[i]
		if u.Size < below && u.LiveRecords > 0 {
			count[u.tier]++
		}
	}
	var active [256]bool
	any := false
	for t, n := range count {
		if n > 0 && n >= minCount {
			active[t], any = true, true
		} else {
			count[t] = 0
		}
	}
	if !any { return sel }
	// Reserve output positions only for packs not already chosen by
	// another selector. An empty selection needs no second count pass.
	var chosen map[int32]bool
	if len(sel) != 0 {
		chosen = make(map[int32]bool,len(sel))
		for i:=range sel { chosen[sel[i].idx]=true }
		for i:=range us {
			u:=&us[i]
			if active[u.tier] && u.Size<below && u.LiveRecords>0 && chosen[u.idx] {
				count[u.tier]--
			}
		}
	}
	n:=len(sel)
	for t,c:=range count {
		count[t]=n
		n+=c
	}
	if n==len(sel){return sel}
	res.ConsolidatedPacks += n-len(sel)
	out:=make([]packUsage,n)
	copy(out,sel)
	for i:=range us {
		u:=&us[i]
		if active[u.tier] && u.Size<below && u.LiveRecords>0 && !chosen[u.idx] {
			at:=count[u.tier]
			out[at]=*u
			count[u.tier]++
			res.ConsolidatedBytes += u.Size
		}
	}
	return out
}'''
Path(sys.argv[2]).write_text(s[:a]+new+s[b:])
