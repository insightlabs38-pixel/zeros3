from pathlib import Path
p=Path(__file__).resolve().parent
base=(p.parent/'ma1308/src/zeros3.go').read_text()
i=base.index('func (s *Store) markMemoForget(')
j=base.index('// ---- the incremental live graph',i)
g=base[i:j].replace('markMemoForget(shas [][32]byte)','ma1313Forget(vs []historyPruneVersion)',1)
g=g.replace('len(shas)','len(vs)').replace('for _, sha := range shas {','for _, selected := range vs {\n   sha:=selected.manSHA')
assert 'range vs' in g and 'len(shas)' not in g
t=(p/'fixture.go.txt').read_text().replace('// INSERT CANDIDATE',g)
(p/'src/ma1313_test.go').write_text(t)
