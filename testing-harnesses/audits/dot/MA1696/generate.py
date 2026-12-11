from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func (s *Store) reachabilityScanOpts(');b=s.index('// Stage 3: merge in enumeration order.',a)
q=s[a:b]
o='''		if ps := s.packSnap(); len(ps.packs) > 0 {
			type pos struct {'''
n='''		if ps := s.packSnap(); len(ps.packs) > 0 && ma1696Sparse && len(visit)*2<ue-ub {
			type ranked struct{ idx,pack int32; off uint64 }
			r:=make([]ranked,len(visit))
			for j,i:=range visit{
				r[j]=ranked{idx:i,pack:-1}
				if loc,ok:=ps.lookup(steps[uniq[i]].sha);ok{r[j].pack,r[j].off=loc.pack,loc.off}
			}
			slices.SortFunc(r,func(a,b ranked)int{return cmp.Or(cmp.Compare(a.pack,b.pack),cmp.Compare(a.off,b.off),cmp.Compare(a.idx,b.idx))})
			for j,v:=range r{visit[j]=v.idx}
		} else if len(ps.packs) > 0 {
			type pos struct {'''
assert q.count(o)==1
s=s[:a]+'var ma1696Sparse bool\n\n'+q.replace(o,n)+s[b:]
p.write_text(s)
