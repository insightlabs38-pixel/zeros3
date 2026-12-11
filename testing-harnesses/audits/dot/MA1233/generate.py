from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'ma1229/src/zeros3.go').read_text()
(p/'src/zeros3.go').write_text(s.replace('ma1229','ma1233'))
