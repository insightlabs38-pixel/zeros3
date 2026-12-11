from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'ma1197/src/zeros3.go').read_text()
assert s.count('ma1197')==3
(p/'src/zeros3.go').write_text(s.replace('ma1197','ma1203'))
