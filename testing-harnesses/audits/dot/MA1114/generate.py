from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'lr416/src/zeros3.go').read_text()
o='type repSSRecipe struct {'
assert s.count(o)==1
s=s.replace(o,o+'\n ma1114Rows []ma1114Block\n ma1114Extras []ma1114Extra',1)
a=s.index('func lr416SparseRange(')
b=s.index('// Port source:',a)
q=s[a:b]
for o,n in [
 ('len(rec.Blocks)','rec.ma1114Count()'),
 ('for i := range rec.Blocks {','for i:=0;i<rec.ma1114Count();i++{'),
 ('int64(rec.Blocks[i].CSize)','int64(rec.ma1114At(i).CSize)'),
 ('int64(rec.Blocks[i].Entries)','int64(rec.ma1114At(i).Entries)'),
 ('bl := &rec.Blocks[bi]','bl:=rec.ma1114At(bi)'),
]:
 assert o in q
 q=q.replace(o,n)
s=s[:a]+q+s[b:]
a=s.index('func repSCReadSSTRange(')
b=s.index('// Structured policy bounds',a)
q=s[a:b]
o='_, parsed, err := repSCparseSSTRecipe(c)'
assert q.count(o)==1
q=q.replace(o,'plan,err:=ma1114Prepared(c)',1)
o='repSSdecodeParsedRange(&out, parsed, func(id repSSID) ([]byte, error) { return c.structuredGet(id) }, off, n, repStructuredSSTLimits())'
assert q.count(o)==1
q=q.replace(o,'lr416SparseRange(&out,plan.rec,c.structuredGet,off,n,repStructuredSSTLimits(),nil,nil,plan.index)',1)
(p/'src'/'zeros3.go').write_text(s[:a]+q+s[b:])
