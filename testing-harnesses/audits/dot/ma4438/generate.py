from pathlib import Path
import sys
src,p=map(Path,sys.argv[1:]);s=src.read_text();at=s.index('// designated reports whether pack idx')
s=s[:at]+'''// placementFlagsRAM reads only the immutable resident locator levels.
func (st *packState) placementFlagsRAM(sum [32]byte, idx int32, target tier) (first,other bool) {
	seen:=false
	step:=func(r *locRec)bool{
		if r.tier()!=target || !st.recLive(r) { return false }
		which:=int32(r.packIdx())
		if !seen {first=which==idx;seen=true}
		if which!=idx {other=true;return true}
		return false
	}
	for _,ix:=range st.levels{
		if r:=ix.find(&sum);r!=nil{
			if step(r){return}
			for _,d:=range ix.dupsOf(&sum){if step(&d){return}}
		}
	}
	return
}
'''+s[at:]
i=s.index('func (s *Store) classifyPackLead(');j=s.index('\n}',i)+3
f=s[i:j]
f=f.replace('var locs [4]packLoc','''var locs [4]packLoc
	resident := !slices.ContainsFunc(st.levels,func(ix *locIndex)bool{return ix.run!=nil||ix.disk!=nil})''')
a=f.index('\n\t\tother, haveTarget, firstTarget');b=f.index('\n\t\t_, isLoose',a)
stock=f[a:b]
f=f[:a]+'''
		var firstTarget,other bool
		if resident{
			firstTarget,other=st.placementFlagsRAM(e.sha,idx,w.t)
		}else{'''+stock.replace('other, haveTarget, firstTarget := false, false, false','haveTarget := false')+'''
		}'''+f[b:]
ref=s[i:j].replace('classifyPackLead(', 'ma4438ClassifyStock(')
s=s[:i]+f+'\n\n'+ref+s[j:]
p.write_text(s)
