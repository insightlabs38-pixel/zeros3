from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index('func consolidateSmallPacks(');b=s.index('\n}\n',a)+3
v=s[a:b]
Path(sys.argv[3]).write_text('package main\n\nimport("maps";"slices")\n\n'+v.replace('func consolidateSmallPacks(','func ma2720StockConsolidate('))
old='''	small := map[tier][]packUsage{}
	for _, u := range us {
		if u.Size < below && u.LiveRecords > 0 {
			small[u.tier] = append(small[u.tier], u)
		}
	}'''
new='''	// Tier lists only need positions. Copy a usage record when it
	// actually joins the result, not while collecting candidates.
	small := map[tier][]int{}
	for i := range us {
		u := &us[i]
		if u.Size < below && u.LiveRecords > 0 {
			small[u.tier] = append(small[u.tier], i)
		}
	}'''
assert v.count(old)==1
v=v.replace(old,new)
old='''		for _, u := range small[t] {
			if !chosen[u.idx] {'''
assert v.count(old)==1
v=v.replace(old,'''		for _, i := range small[t] {
			u := &us[i]
			if !chosen[u.idx] {''').replace('sel = append(sel, u)','sel = append(sel, *u)')
Path(sys.argv[2]).write_text(s[:a]+v+s[b:])
