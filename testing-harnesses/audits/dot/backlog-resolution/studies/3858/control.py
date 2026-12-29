import pathlib,sys
p=pathlib.Path(sys.argv[1]);s=p.read_text();a=s.index('func (x *rsIndex) postings(');b=s.index('\nfunc rsHolds',a);post=s[a:b].replace('func (x *rsIndex) postings(h uint64) []int32','func (x *rsIndex) postingSpan3858(h uint64) rsPostingSpan3858',1).replace('return x.nodes[i:k]','return rsPostingSpan3858{uint32(i),uint32(k)}',1)
a=s.index('func (x *rsIndex) rank(');b=s.index('\nfunc (c *rsCand) weight',a);r=s[a:b].replace('func (x *rsIndex) rank(','func (x *rsIndex) rankCompact3858(',1)
needle='pl := make([][]int32, len(tf))';assert r.count(needle)==1;r=r.replace(needle,'pl := make([]rsPostingSpan3858,len(tf))')
needle='ps := x.postings(f.h)\n\t\tpl[i] = ps';assert r.count(needle)==1;r=r.replace(needle,'span:=x.postingSpan3858(f.h)\n\t\tpl[i]=span\n\t\tps:=x.nodes[span.lo:span.hi]')
needle='for i, ps := range pl {';assert r.count(needle)==1;r=r.replace(needle,'for i,span:=range pl {\n\t\tps:=x.nodes[span.lo:span.hi]')
p.write_text(s+'\n\ntype rsPostingSpan3858 struct{lo,hi uint32}\n'+post+'\n'+r+'\n')
