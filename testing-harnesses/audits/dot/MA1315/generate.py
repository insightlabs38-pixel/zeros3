from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'ma1308/src/zeros3.go').read_text()
i=s.index('func (s *Store) markMemoForget(')
j=s.index('// ---- the incremental live graph',i)
old=s[i:j]
g=old.replace('markMemoForget(shas [][32]byte)','markMemoForget(vs []historyPruneVersion)',1)
g=g.replace('len(shas)','len(vs)').replace('for _, sha := range shas {','for _, selected := range vs {\n   sha:=selected.manSHA')
assert 'range vs' in g and 'len(shas)' not in g
s=s.replace(old,g,1)
a='''shas := make([][32]byte, 0, len(res.Versions))
		for _, v := range res.Versions {
			shas = append(shas, v.manSHA)
		}
		s.markMemoForget(shas)'''
assert s.count(a)==1
s=s.replace(a,'s.markMemoForget(res.Versions)',1)
(p/'src/zeros3.go').write_text(s)
fixture=(p.parent/'ma1313/fixture.go.txt').read_text()
fixture=fixture.replace('// INSERT CANDIDATE',old.replace('markMemoForget(','ma1315LegacyForget(',1))
fixture=fixture.replace('s.markMemoForget(keys)','s.ma1315LegacyForget(keys)').replace('candidate.ma1313Forget(v)','candidate.markMemoForget(v)')
fixture=fixture.replace('ma1313','ma1315').replace('TestMA1313PruneMemoForgetNoCopy','TestMA1315PruneMemoForgetNoCopy')
(p/'src/ma1315_test.go').write_text(fixture)
