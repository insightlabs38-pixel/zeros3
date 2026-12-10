from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'ma1107/src/zeros3.go').read_text().replace('ma1107','ma1115')
a=s.index('func repPQParseRecipeLayout(')
b=s.index('// Port source: zeros3-z3/parquetz3/rle.go',a)
q=s[a:b]
o='func repPQParseRecipeLayout(b []byte, lim repPQLimits, compact bool) (*repPQRecipe, error) {'
assert q.count(o)==1
q=q.replace(o,o+'''
  mode:=0;if compact{mode=1}
  return ma1115ParseMode(b,lim,mode)
}
func ma1115ParseMode(b []byte,lim repPQLimits,mode int)(*repPQRecipe,error){
  compact:=mode==1
  projected:=mode==2
''',1)
o='''	if compact {
		out.compactSegs = make([]repPQCompactSeg, 0, min(nsegs, 1<<16))'''
assert q.count(o)==1
q=q.replace(o,'''    if projected{
      out.ma1115Rows=make([]ma1115Seg,0,min(nsegs,1<<16));out.ma1115Raw=b
    }else '''+o.lstrip(),1)
for o,n in [
 ('s := repPQSeg{Kind: r.byte(), DictSeg: -1}','s := repPQSeg{Kind:r.byte(),DictSeg:-1}\n rawOff:=0'),
 ('s.Frame = r.take(r.uv(uint64(lim.MaxFooter)))','s.Frame=r.take(r.uv(uint64(lim.MaxFooter)))\n rawOff=r.pos-len(s.Frame)'),
 ('s.Hdr = r.take(r.uv(uint64(lim.MaxHeader)))','s.Hdr=r.take(r.uv(uint64(lim.MaxHeader)))\n rawOff=r.pos-len(s.Hdr)'),
]:
 assert q.count(o)==1
 q=q.replace(o,n,1)
o='''		if compact {
			slim, err := repPQProjectSegment(s)'''
assert q.count(o)==1
q=q.replace(o,'''        if projected{
           z,e:=ma1115PackProjected(s,rawOff);if e!=nil{return nil,e}
           out.ma1115Rows=append(out.ma1115Rows,z)
        }else '''+o.lstrip(),1)
o='''		if compact {
			s := &out.compactSegs[i]'''
assert q.count(o)==1
q=q.replace(o,'''        if projected{
            s:=&out.ma1115Rows[i]
            kind,comp,member,compMember,explicit=s.kind,s.comp,int(s.member),int(s.compMember),s.flags&1!=0
        }else '''+o.lstrip(),1)
s=s[:a]+q+s[b:]
a=s.index('func repSCparseParquetLayout(')
b=s.index('// Port source: zeros3-z3/repz3/kinds/parquet.go',a)
q=s[a:b]
o='func repSCparseParquetLayout(c *repCall, compact bool) ([]byte, *repPQRecipe, error) {'
assert q.count(o)==1
q=q.replace(o,o+'''
  mode:=0;if compact{mode=1};return ma1115ParseNative(c,mode)
}
func ma1115ParseNative(c *repCall,mode int)([]byte,*repPQRecipe,error){
''',1)
o='repPQParseRecipeLayout(rec, repStructuredParquetLimits(), compact)'
assert q.count(o)==1
q=q.replace(o,'ma1115ParseMode(rec,repStructuredParquetLimits(),mode)',1)
(p/'src'/'zeros3.go').write_text(s[:a]+q+s[b:])
