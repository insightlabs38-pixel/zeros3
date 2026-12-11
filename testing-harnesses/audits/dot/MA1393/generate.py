from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'ma1391/src/zeros3.go').read_text()
a='if useful<6{return nil}'
assert s.count(a)==1
s=s.replace(a,a+'\n fireTestHook("ma1393-held-window")')
(p/'src/zeros3.go').write_text(s)
