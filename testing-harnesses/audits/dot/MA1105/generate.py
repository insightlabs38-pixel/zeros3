from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'ma1103/src/zeros3.go').read_text()
a=s.index('func repSCParquetRangePlan(')
b=s.index('type repPQRecipe struct',a)
q=s[a:b]
o='if rc := c.env.Cache; rc != nil && !c.env.noVerify {'
assert q.count(o)==1
q=q.replace(o,'if rc := c.env.Cache; rc != nil && !c.env.noVerify&&ma1105Policy.Load() {',1)
(p/'src'/'zeros3.go').write_text(s[:a]+q+s[b:])
