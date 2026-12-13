#!/usr/bin/env python3
from pathlib import Path
import sys
a,b=sys.argv[1:]
s=Path(a).read_text()
i=s.index('func (st *packState) ma2826RetireOrdinals(')
j=s.index('func (st *packState) ma2826StockOrdinals(',i)
f=s[i:j]
f=f.replace('func (st *packState) ma2826RetireOrdinals(', 'func (st *packState) ma2828Indexed(', 1)
o='''	if !ma2826Inverted {
		return st.ma2826StockOrdinals(retired,doomed)
	}
'''
assert f.count(o)==1
f=f.replace(o,'')
f=f.replace('var ma2826Inverted=os.Getenv("MA2826_MODE")=="indexed"\n','')
new='''func (st *packState) ma2826RetireOrdinals(retired *retireSet, doomed []packUsage) []int32 {
	switch ma2828Mode {
	case "indexed":
		return st.ma2828Indexed(retired,doomed)
	case "grouped":
		return st.ma2828Grouped(retired,doomed)
	case "guarded":
		if len(doomed) <= 2 || len(st.packs) < 512 {
			return st.ma2826StockOrdinals(retired,doomed)
		}
		if len(st.packs)>=32768 && len(doomed)>=16 {
			active:=0
			for _,u:=range doomed {
				if retired.m[[2]string{u.Tier,u.ID}]!=nil {active++}
			}
			if active>=16 {return st.ma2828Indexed(retired,doomed)}
		}
		return st.ma2828Grouped(retired,doomed)
	default:
		return st.ma2826StockOrdinals(retired,doomed)
	}
}

var ma2828Mode = os.Getenv("MA2826_MODE")

func (st *packState) ma2828Grouped(retired *retireSet, doomed []packUsage) []int32 {
	// Small tier lists have no ID hashing in the descriptor scan.
	var small [numTiers][8]string
	var wanted [numTiers][]string
	n:=0
	for _,u:=range doomed {
		e:=retired.m[[2]string{u.Tier,u.ID}]
		if e==nil {continue}
		if u.tier>=numTiers {return st.ma2826StockOrdinals(retired,doomed)}
		if wanted[u.tier]==nil {wanted[u.tier]=small[u.tier][:0]}
		wanted[u.tier]=append(wanted[u.tier],u.ID)
		e.swapped=true
		n++
	}
	if n==0{return nil}
	var idx []int32
	for i:=range st.packs {
		p:=&st.packs[i]
		if p.tier>=numTiers {continue}
		for _,id:=range wanted[p.tier] {
			if p.id==id && !st.isGone(uint32(i)) {
				idx=append(idx,int32(i))
				break
			}
		}
	}
	return idx
}

'''
Path(b).write_text(s[:i]+new+f+s[j:])
