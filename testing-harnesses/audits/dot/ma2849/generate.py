#!/usr/bin/env python3
from pathlib import Path
import sys
a,b=sys.argv[1:]
s=Path(a).read_text()
o='''type packState struct {
	packs  []packInfo'''
assert s.count(o)==1
s=s.replace(o,'''type packState struct {
	ma2849Needles []uint64
	packs  []packInfo''',1)
lo=s.index('func (st *packState) withPackF(')
hi=s.index('\n}\n',lo)+3
f=s[lo:hi]
o='''	for i, p := range st.packs {
		if p.id == info.id && p.tier == info.tier && !st.isGone(uint32(i)) {
			return st, nil
		}
	}'''
n='''	needles:=st.ma2849Needles
	matched:=func(i int)bool{
		p:=&st.packs[i]
		return p.id==info.id && p.tier==info.tier && !st.isGone(uint32(i))
	}
	h:=uint64(0)
	if ma2849Use && len(needles)>0&&len(needles)==len(st.packs){
		h=ma2849Needle(info.tier,info.id)
		for i,sig:=range needles {
			if sig==h && matched(i){return st,nil}
		}
	}else{
		for i:=range st.packs {if matched(i){return st,nil}}
	}'''
assert f.count(o)==1
f=f.replace(o,n,1)
f=f.replace('if !st.extended.CompareAndSwap(false, true) {','share := st.extended.CompareAndSwap(false,true)\n\tif !share {',1)
o='''	return st.addRecords(next, uint32(len(st.packs)), info.tier, entries, frozen)'''
n='''	if ma2849Use && len(next.packs)>=4096 {
		if len(needles)>0 && len(needles)==len(st.packs) {
			if !share {needles=slices.Clip(needles)}
			next.ma2849Needles=append(needles,h)
		}else{
			// Own a fresh coherent side column before this snapshot publishes.
			next.ma2849Needles=make([]uint64,len(next.packs),cap(next.packs))
			for i,p:=range next.packs {next.ma2849Needles[i]=ma2849Needle(p.tier,p.id)}
		}
	}
	return st.addRecords(next, uint32(len(st.packs)), info.tier, entries, frozen)'''
assert f.count(o)==1
f=f.replace(o,n,1)
f+='''
var ma2849Use = os.Getenv("MA2849_MODE")=="column"

func ma2849Needle(t tier,id string) uint64 {
	x:=uint64(t)<<56
	for k:=0;k<min(7,len(id));k++ {x|=uint64(id[k])<<uint(8*k)}
	return x
}
'''
s=s[:lo]+f+s[hi:]
for name in ("withoutPacks","withRecords"):
    i=s.index("func (st *packState) "+name+"(")
    j=s.index('\n}\n',i)+3
    f=s[i:j]
    assert f.count('&packState{')==1
    s=s[:i]+f.replace('&packState{','&packState{ma2849Needles: st.ma2849Needles, ',1)+s[j:]
Path(b).write_text(s)
