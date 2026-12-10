from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'ma1103/src/zeros3.go').read_text()
o='type repPQRecipe struct {'
assert s.count(o)==1
s=s.replace(o,o+'\n ma1107Rows []ma1107Seg\n ma1107Raw []byte',1)
for name,out in [
 ('segmentCount','if r.ma1107Rows!=nil{return len(r.ma1107Rows)}'),
 ('segmentOff','if r.ma1107Rows!=nil{return r.ma1107Rows[i].off}'),
 ('segmentEnd','if r.ma1107Rows!=nil{x:=&r.ma1107Rows[i];return x.off+x.total}'),
 ('segmentAt','if r.ma1107Rows!=nil{return ma1107SegmentAt(r,i)}'),
]:
 a=s.index('func (r *repPQRecipe) '+name+'(')
 k=s.index('{',a)+1
 s=s[:k]+'\n '+out+s[k:]
a=s.index('func repSCParquetRangePlan(')
b=s.index('type repPQRecipe struct',a)
q=s[a:b]
assert q.count('if rc := c.env.Cache; rc != nil && !c.env.noVerify {')==1
s=s[:a]+'''func repSCParquetRangePlan(c *repCall)(*repPQRecipe,error){return ma1107Typed(c)}

'''+s[b:]
(p/'src'/'zeros3.go').write_text(s)
