from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'ma1085/src/zeros3.go').read_text()
a=s.index('func repSCParquetRangeTo(')
b=s.index('// Port source: zeros3-z3/repz3/kinds/sst.go',a)
q=s[a:b]
o='_, parsed, err := repSCparseParquetRecipe(c)'
assert q.count(o)==1
s=s[:a]+q.replace(o,'parsed,err:=ma1098Typed(c)',1)+s[b:]
o='type repPQRecipe struct {'
assert s.count(o)==1
s=s.replace(o,o+'\n ma1098Slim []ma1098Seg',1)
o='s := &d.rec.Segs[si]'
assert s.count(o)==3
s=s.replace(o,'s := d.rec.ma1098At(si)')
a=s.index('func repPQdecodeRange(')
b=s.index('// repPQreplayTokens bounds',a)
q=s[a:b]
r={
 'lo, hi := 0, len(rec.Segs)':'lo,hi:=0,rec.ma1098Count()',
 'rec.Segs[m].Off+rec.Segs[m].Total':'rec.ma1098End(m)',
 '''for si := lo; si < len(rec.Segs) && rec.Segs[si].Off < end; si++ {
		s := &rec.Segs[si]''':'''for si:=lo;si<rec.ma1098Count();si++{
        if rec.ma1098Off(si)>=end{break}
        s:=rec.ma1098At(si)'''
}
for o,n in r.items():
 assert q.count(o)==1
 q=q.replace(o,n,1)
s=s[:a]+q+s[b:]
(p/'src'/'zeros3.go').write_text(s)
