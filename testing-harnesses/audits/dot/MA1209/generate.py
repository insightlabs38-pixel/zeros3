from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'ma1204/src/zeros3.go').read_text().replace('ma1204','ma1209')
(p/'src/zeros3.go').write_text(s)
