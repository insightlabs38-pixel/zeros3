from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'ma1202/src/zeros3.go').read_text()
assert 'ma1202PrefetchGap' in s
(p/'src/zeros3.go').write_text(s.replace('ma1202','ma1205'))
