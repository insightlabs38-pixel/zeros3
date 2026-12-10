from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'lr430/src/lr430_test.go').read_text()
s=s.replace('TestLR430OfficialArchiveHoldout','TestLR432PhaseSwitchCost')
a=s.index('for _, total := range')
b=s.index('l.s.SetWindowCache(0)',a)
s=s[:a]+(p/'bench.go.txt').read_text()+s[b:]
s=s.replace('../inputs/','../../lr430/inputs/')
(p/'src/lr432_test.go').write_text(s)
