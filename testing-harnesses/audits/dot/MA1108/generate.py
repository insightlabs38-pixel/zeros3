from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'lr415/src/zeros3.go').read_text()
a=s.index('func repSCReadSSTRange(')
b=s.index('// Structured policy bounds',a)
q=s[a:b]
o='_, parsed, err := repSCparseSSTRecipe(c)'
assert q.count(o)==1
q=q.replace(o,'plan,err:=ma1108Prepared(c)',1)
o='repSSdecodeParsedRange(&out, parsed, func(id repSSID) ([]byte, error) { return c.structuredGet(id) }, off, n, repStructuredSSTLimits())'
assert q.count(o)==1
q=q.replace(o,'lr415SavedRange(&out,plan.rec,func(id repSSID)([]byte,error){return c.structuredGet(id)},off,n,repStructuredSSTLimits(),plan.offsets,plan.entries)',1)
(p/'src'/'zeros3.go').write_text(s[:a]+q+s[b:])
