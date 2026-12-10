from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'ma1085/src/zeros3.go').read_text()
a=s.index('func repSCParquetRangeTo(')
b=s.index('// Port source: zeros3-z3/repz3/kinds/sst.go',a)
q=s[a:b]
o='_, parsed, err := repSCparseParquetRecipe(c)'
assert q.count(o)==1
q=q.replace(o,'parsed,err:=ma1096Typed(c)',1)
(p/'src'/'zeros3.go').write_text(s[:a]+q+s[b:])
