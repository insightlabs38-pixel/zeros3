from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'ma1106/src/zeros3.go').read_text()
o='type repPQdecoder struct {'
assert s.count(o)==1
s=s.replace(o,o+'\n colBase int',1)
a=s.index('func repPQnewDecoder(')
b=s.index('// Port source: zeros3-z3/parquetz3/decode.go',a)
q=s[a:b]
q=q.replace('d := &repPQdecoder','return repPQnewDecoderForSpan(rec,get,lim,-1)\n}\nfunc repPQnewDecoderForSpan(rec *repPQRecipe,get repPQGetter,lim repPQLimits,only int)*repPQdecoder{\n d := &repPQdecoder',1)
o='d.cols = make([]repPQcolState, len(rec.Cols))\n\tfor i := range rec.Cols {\n\t\tc := &rec.Cols[i]'
assert q.count(o)==1
q=q.replace(o,'''span:=rec.Cols
 if only>=0{
  d.colBase=only
  span=span[only:only+1]
 }
 d.cols=make([]repPQcolState,len(span))
 for i:=range span{
  c:=&span[i]''',1)
s=s[:a]+q+s[b:]
for old,new,count in [('cs := &d.cols[ci]','cs:=&d.cols[ci-d.colBase]',1),('cs := &d.cols[s.Col]','cs:=&d.cols[s.Col-d.colBase]',2),('prev := &d.cols[d.activeCol]','prev:=&d.cols[d.activeCol-d.colBase]',1)]:
 assert s.count(old)==count
 s=s.replace(old,new)
a=s.index('func repPQdecodeRange(');b=s.index('// repPQreplayTokens',a)
q=s[a:b]
assert q.count('d := repPQnewDecoder(rec, get, lim)')==1
q=q.replace('d := repPQnewDecoder(rec, get, lim)','',1)
i=q.index('\n\t// Pages whose compression')
q=q[:i]+'''
 // One overlapping data/dictionary page references only its own
 // column; the parser resolves DictSeg from that column's history.
 // Cross-page and small schemas use the ordinary full decoder.
 only:=-1
 if len(rec.Cols)>=64&&n>0&&lo<rec.segmentCount()&&end<=rec.segmentEnd(lo){
  row:=rec.segmentAt(lo)
  if row.Kind==repPQSegDict||row.Kind==repPQSegData{only=row.Col}
 }
 d:=repPQnewDecoderForSpan(rec,get,lim,only)
'''+q[i:]
(p/'src/zeros3.go').write_text(s[:a]+q+s[b:])
