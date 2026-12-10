from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'ma1098/src/zeros3.go').read_text().replace('ma1098','ma1099')
a=s.index('func repPQParseRecipe(')
b=s.index('// Port source: zeros3-z3/parquetz3/rle.go',a)
q=s[a:b]
o='func repPQParseRecipe(b []byte, lim repPQLimits) (*repPQRecipe, error) {'
assert q.count(o)==1
q=q.replace(o,o+'''
    return ma1099ParseKind(b,lim,false)
}
func ma1099ParseKind(b []byte,lim repPQLimits,compact bool)(*repPQRecipe,error){
''',1)
o='out.Segs = make([]repPQSeg, 0, min(nsegs, 1<<16))'
assert q.count(o)==1
q=q.replace(o,'''if compact {
     out.ma1099Slim=make([]ma1099Seg,0,min(nsegs,1<<16))
    }else{out.Segs=make([]repPQSeg,0,min(nsegs,1<<16))}''',1)
o='out.Segs = append(out.Segs, s)'
assert q.count(o)==1
q=q.replace(o,'''if compact{
        slim,err:=ma1099Pack(s)
        if err!=nil{return nil,err}
        out.ma1099Slim=append(out.ma1099Slim,slim)
       }else{out.Segs=append(out.Segs,s)}''',1)
o='''	for i := range out.Segs {
		s := &out.Segs[i]
		switch s.Kind {'''
assert q.count(o)==1
q=q.replace(o,'''    for i:=0;i<out.ma1099Count();i++{
        var kind,comp uint8
        var member,compMember int
        var explicit bool
        if compact{
         s:=&out.ma1099Slim[i]
         kind,comp,member,compMember,explicit=s.kind,s.comp,int(s.member),int(s.compMember),s.flags&1!=0
        }else{
         s:=&out.Segs[i]
         kind,comp,member,compMember,explicit=s.Kind,s.Comp,s.Member,s.CompMember,s.DictExplicit
        }
        switch kind {''',1)
a0=q.index('switch kind {')
b0=q.index('\n\tfor i := range out.Cols {',a0)
seg=q[a0:b0]
for o,n in [('s.Member','member'),('s.DictExplicit','explicit'),('s.Kind','kind'),('s.CompMember','compMember'),('s.Comp','comp')]:
 seg=seg.replace(o,n)
q=q[:a0]+seg+q[b0:]
s=s[:a]+q+s[b:]
a=s.index('func repSCparseParquetRecipe(')
b=s.index('// Port source: zeros3-z3/repz3/kinds/parquet.go',a)
q=s[a:b]
o='func repSCparseParquetRecipe(c *repCall) ([]byte, *repPQRecipe, error) {'
assert q.count(o)==1
q=q.replace(o,o+'''
 return ma1099ParseNative(c,false)
}
func ma1099ParseNative(c *repCall,compact bool)([]byte,*repPQRecipe,error){
''',1)
o='repPQParseRecipe(rec, repStructuredParquetLimits())'
assert q.count(o)==1
q=q.replace(o,'ma1099ParseKind(rec,repStructuredParquetLimits(),compact)',1)
(p/'src'/'zeros3.go').write_text(s[:a]+q+s[b:])
