#!/usr/bin/env python3
import pathlib
import sys
p,out,control=map(pathlib.Path,sys.argv[1:])
s=p.read_text()
a=s.index('func maintMergeSmall(')
b=s.index('\n}',a)+2
orig=s[a:b]
m=orig
def rep(a,b):
    global m
    assert m.count(a)==1,a
    m=m.replace(a,b)
rep('byTier := map[tier][]packUsage{}\n\tfor _, u := range small {','''type sealEntry struct {
		pos int
		mod time.Time
	}
	byTier := map[tier][]sealEntry{}
	for i, u := range small {''')
rep('byTier[u.tier] = append(byTier[u.tier], u)','byTier[u.tier] = append(byTier[u.tier], sealEntry{pos: i})')
rep('''		at := make(map[int32]time.Time, len(us))
		for _, u := range us {
			if fi, err := os.Stat(st.packs[u.idx].path); err == nil {
				at[u.idx] = fi.ModTime()
			}
		}
		slices.SortStableFunc(us, func(a, b packUsage) int {
			return cmp.Or(at[a.idx].Compare(at[b.idx]), cmp.Compare(a.ID, b.ID))
		})''','''		for i := range us {
			if fi, err := os.Stat(st.packs[small[us[i].pos].idx].path); err == nil {
				us[i].mod = fi.ModTime()
			}
		}
		slices.SortStableFunc(us, func(a, b sealEntry) int {
			return cmp.Or(a.mod.Compare(b.mod), cmp.Compare(small[a.pos].ID, small[b.pos].ID))
		})''')
rep('b += u.Size','b += small[u.pos].Size')
rep('for _, u := range us[best : best+smallMergeFanIn] {\n\t\t\tu.gain', 'for _, e := range us[best : best+smallMergeFanIn] {\n\t\t\tu := small[e.pos]\n\t\t\tu.gain')
out.write_text(s[:a]+m+s[b:])
control.write_text('package main\nimport("cmp";"math";"maps";"os";"slices";"time")\n'+orig.replace('func maintMergeSmall(', 'func stockMA4996MergeSmall(')+'\n')
