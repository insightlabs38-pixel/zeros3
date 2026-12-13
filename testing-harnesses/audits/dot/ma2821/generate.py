#!/usr/bin/env python3
from pathlib import Path
import sys
a,b=sys.argv[1:]
s=Path(a).read_text()
i=s.index('func (cc *coldCarry) families(')
j=s.index('\n}\n',i)+3
old=s[i:j].replace('families(', 'ma2821FamilyCopies(', 1)
new='''func (cc *coldCarry) families(g []compactCandidate,min,minStored int64) [][]compactCandidate {
	if !ma2821Families {
		return cc.ma2821FamilyCopies(g,min,minStored)
	}
	type familyKey struct {ok bool; dict [32]byte}
	type familyTotals struct {logical, stored int64; n, out int}
	indices:=make(map[familyKey]int)
	var totals []familyTotals
	for i:=range g {
		c:=&g[i]
		r,ok:=cc.recs[c.sum]
		key:=familyKey{ok,r.dict}
		pos,exists:=indices[key]
		if !exists {
			pos=len(totals)
			indices[key]=pos
			totals=append(totals,familyTotals{out:-1})
		}
		t:=&totals[pos]
		if ok {t.out=0}
		t.n++
		t.logical+=c.size
		t.stored+=int64(r.e.stored)
	}
	if len(totals)<2 {return [][]compactCandidate{g}}
	qualified,ordinary:=0,len(g)
	for i:=range totals {
		t:=&totals[i]
		if t.out==0 && t.logical>=min && t.stored>=minStored {
			qualified++
			t.out=qualified
			ordinary-=t.n
		}
	}
	if qualified==0 {return [][]compactCandidate{g}}
	out:=make([][]compactCandidate,qualified+1)
	if ordinary>0 {out[0]=make([]compactCandidate,0,ordinary)}
	for _,t:=range totals {
		if t.out>0 {out[t.out]=make([]compactCandidate,0,t.n)}
	}
	for i:=range g {
		c:=&g[i]
		r,ok:=cc.recs[c.sum]
		pos:=totals[indices[familyKey{ok,r.dict}]].out
		pos=max(pos,0)
		out[pos]=append(out[pos],*c)
	}
	if ordinary==0 {out=out[1:]}
	return out
}
var ma2821Families = os.Getenv("MA2821_MODE") == "counts"
'''
Path(b).write_text(s[:i]+new+'\n'+old+s[j:])
