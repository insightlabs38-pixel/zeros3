from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:]);s=a.read_text()
x='''	if int64(len(b)) <= int64(e.opt.FrameInline) {
		e.rec.Segs = append(e.rec.Segs, repPQSeg{Kind: repPQSegFrame, Frame: b})'''
assert s.count(x)==1
f='''	if s.Kind==repPQSpanGap && s.Len>64<<10 && s.Len<=2<<20 && ma4470GapMode!=0 {
		if cuts:=e.ma4470GapCuts(s);len(cuts)>2 {
			for j:=1;j<len(cuts);j++{
				p:=b[cuts[j-1]:cuts[j]]
				m,err:=e.component("frame",p)
				if err!=nil{return err}
				e.rec.Segs=append(e.rec.Segs,repPQSeg{Kind:repPQSegFrameComp,Member:m,Len:int64(len(p))})
			}
			return nil
		}
	}
'''
s=s.replace(x,f+x)
i=s.index('// Port source: zeros3-z3/parquetz3/encode.go\nfunc (e *repPQencoder) streams')
s=s[:i]+'''var ma4470GapMode int

func (e *repPQencoder) ma4470GapCuts(s repPQSpan) []int64 {
    // Only enable for a genuinely metadata-heavy gap with at least two
    // complete, disjoint validated Bloom byte ranges.
    var regions [][2]int64
    end:=s.Off+s.Len
    for _,rg:=range e.f.RowGroups{for _,ch:=range rg.Chunks{
        o,n:=ch.Bloom[0],ch.Bloom[1]
        if n>0&&o>=s.Off&&o<end&&n<=end-o{
            regions=append(regions,[2]int64{o-s.Off,o-s.Off+n})
            if len(regions)>128{return nil}
        }
    }}
    if len(regions)<2{return nil}
    slices.SortFunc(regions,func(x,y [2]int64)int{return cmp.Or(cmp.Compare(x[0],y[0]),cmp.Compare(x[1],y[1]))})
    compact:=regions[:0]
    for _,r:=range regions{
        if len(compact)>0 {
            last:=compact[len(compact)-1]
            if last==r{continue}
            if r[0]<last[1]{return nil}
        }
        compact=append(compact,r)
    }
    if len(compact)<2{return nil}
    var cut []int64
    cut=append(cut,0)
    if ma4470GapMode==1{
        for _,r:=range compact{if r[0]>cut[len(cut)-1]{cut=append(cut,r[0])};cut=append(cut,r[1])}
    }else{
        for p:=int64(32<<10);p<s.Len;p+=32<<10{cut=append(cut,p)}
    }
    if cut[len(cut)-1]!=s.Len{cut=append(cut,s.Len)}
    if len(cut)>128{return nil}
    return cut
}

'''+s[i:]
b.write_text(s)
