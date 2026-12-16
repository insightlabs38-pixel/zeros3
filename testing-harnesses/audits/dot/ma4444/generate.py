from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:]);s=a.read_text()
i=s.index('func (s *Store) placeRedo(');j=s.index('\n}',i)+3
old=s[i:j];stock=old.replace('placeRedo(', 'ma4444PlaceRedoStock(')
needle='''	for sum := range sums {
		for _, loc := range st.appendLocs(locs[:0], sum) {
			redo[loc.pack] = true
		}
	}'''
assert old.count(needle)==1
new='''	quietAppend:=g==s.graph && len(st.packs)>len(c.st.packs) &&
	len(g.flipP)==0 && len(c.tr)==0 && len(tg.tr)==0 &&
	!placeClassVerify
	var beforeBuffer [8]packLoc
	for sum := range sums {
		all:=st.appendLocs(locs[:0], sum)
		if quietAppend {
			if want,live:=tg.of(sum);!live{continue}else{
				first:=func(l []packLoc)int32{
					for _,x:=range l{if x.tier==want.t{return x.pack}}
					return -1
				}
				p,q:=first(c.st.appendLocs(beforeBuffer[:0],sum)),first(all)
				if p==q { continue }
				if p>=0&&q>=0 {
					redo[p],redo[q]=true,true
					continue
				}
			}
		}
		for _, loc := range all {
			redo[loc.pack] = true
		}
	}'''
f=old.replace(needle,new)
s=s[:i]+f+'\n\n'+stock+s[j:]
b.write_text(s)
