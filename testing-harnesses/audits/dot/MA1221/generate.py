from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'ma1214/src/zeros3.go').read_text().replace('ma1214','ma1221')
a='if ma1221Projection.Load(){'
assert s.count(a)==1
s=s.replace(a,'ma1221Plans.Add(1)\n  '+a,1)
(p/'src/zeros3.go').write_text(s)
