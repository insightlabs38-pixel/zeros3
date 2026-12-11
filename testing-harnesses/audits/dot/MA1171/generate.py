from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'ma1168/src/zeros3.go').read_text()
a='if already+p.cost+charge>512<<10{return}'
assert s.count(a)==1
s=s.replace(a,'if already+p.cost+charge>ma1171Budget.Load(){return}',1)
(p/'src/zeros3.go').write_text(s)
