from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'recovery-df6970/src/zeros3.go').read_text()
i=s.index('func parsePruneHistoryPayload(')
j=s.index('// removeHistoryLocked',i)
g=s[i:j].replace('func parsePruneHistoryPayload(','func ma1305Parse(',1)
a='if u, err := uuid.Parse(id); err != nil || u.String() != id {'
assert g.count(a)==1
g=g.replace(a,'if _, ok := nsParseUUID(id); !ok {')
t=(p/'fixture.go.txt').read_text().replace('// INSERT CANDIDATE',g)
(p/'src/ma1305_test.go').write_text(t)
