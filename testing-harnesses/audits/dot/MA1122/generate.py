from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'ma1106/src/zeros3.go').read_text()
o='type repPQdecoder struct {'
assert s.count(o)==1
s=s.replace(o,o+'''
    singleCol int
    singleState *repPQcolState''',1)
a=s.index('func repPQnewDecoder(')
b=s.index('// Port source: zeros3-z3/parquetz3/decode.go',a)
q=s[a:b]
q=q.replace('d := &repPQdecoder','return repPQnewDecoderForRange(rec,get,lim,-1)\n}\nfunc repPQnewDecoderForRange(rec *repPQRecipe,get repPQGetter,lim repPQLimits,only int)*repPQdecoder{\n d := &repPQdecoder',1)
q=q.replace('d.get = get','''d.get = get
 d.singleCol=only
 if only>=0{
  c:=&rec.Cols[only]
  d.singleState=&repPQcolState{spec:repPQcolSpec{Phys:c.Phys,TypeLen:c.TypeLen,MaxDef:c.MaxDef},dictSeg:-1}
  return d
 }''',1)
q+='''
func (d *repPQdecoder) colState(i int)*repPQcolState{
 if d.singleState!=nil&&i==d.singleCol{return d.singleState}
 return &d.cols[i]
}
'''
s=s[:a]+q+s[b:]
for old,new,count in [('cs := &d.cols[ci]','cs:=d.colState(ci)',1),('cs := &d.cols[s.Col]','cs:=d.colState(s.Col)',2),('prev := &d.cols[d.activeCol]','prev:=d.colState(d.activeCol)',1)]:
 assert s.count(old)==count
 s=s.replace(old,new)
a=s.index('func repPQdecodeRange(');b=s.index('// repPQreplayTokens',a)
q=s[a:b]
assert q.count('d := repPQnewDecoder(rec, get, lim)')==1
q=q.replace('d := repPQnewDecoder(rec, get, lim)','',1)
marker='\n\t// Pages whose compression'
i=q.index(marker)
q=q[:i]+'''
 only:=-1
 if ma1122Narrow.Load()&&len(rec.Cols)>=64&&n>0&&lo<rec.segmentCount()&&end<=rec.segmentEnd(lo){
  row:=rec.segmentAt(lo)
  if row.Kind==repPQSegDict||row.Kind==repPQSegData{only=row.Col;ma1122Used.Add(1)}
 }
 d:=repPQnewDecoderForRange(rec,get,lim,only)
'''+q[i:]
(p/'src/zeros3.go').write_text(s[:a]+q+s[b:])
