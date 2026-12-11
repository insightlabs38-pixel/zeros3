from pathlib import Path
p=Path(__file__).resolve().parent
base=(p.parent/'recovery-df6970/src/zeros3.go').read_text()
a=base.index('func (g *nsGen) decodeHistory(');b=base.index('// skipRef skips',a)
legacy=base[a:b].replace('func (g *nsGen) decodeHistory(','func (g *nsGen) ma1300LegacyDecode(',1)
t=(p/'fixture.go.txt').read_text().replace('// INSERT LEGACY DECODER',legacy)
(p/'src/ma1300_test.go').write_text(t)
