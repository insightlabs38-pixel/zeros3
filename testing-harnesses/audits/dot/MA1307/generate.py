from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'ma1299/src/zeros3.go').read_text()
base=(p.parent/'recovery-df6970/src/zeros3.go').read_text()
a='if u, err := uuid.Parse(id); err != nil || u.String() != id {'
assert s.count(a)==1
(p/'src/zeros3.go').write_text(s.replace(a,'if _, ok := nsParseUUID(id); !ok {',1))
i=base.index('func parsePruneHistoryPayload(')
j=base.index('// removeHistoryLocked',i)
old=base[i:j].replace('parsePruneHistoryPayload(','ma1307LegacyParse(',1)
fixture=(p.parent/'ma1305/fixture.go.txt').read_text()
fixture=fixture.replace('"bytes"','"bytes";"uuid"',1)
fixture=fixture.replace('// INSERT CANDIDATE',old,1).replace('TestMA1305PruneVersionCanonical','TestMA1307PruneVersionCanonical')
fixture=fixture.replace('a,e:=parsePruneHistoryPayload(wire);b,f:=ma1305Parse(wire)','a,e:=ma1307LegacyParse(wire);b,f:=parsePruneHistoryPayload(wire)')
fixture=fixture.replace('expected[i],e=parsePruneHistoryPayload(f)','expected[i],e=ma1307LegacyParse(f)')
fixture=fixture.replace('if mode==0{got[i],e=parsePruneHistoryPayload(f)}else{got[i],e=ma1305Parse(f)}','if mode==0{got[i],e=ma1307LegacyParse(f)}else{got[i],e=parsePruneHistoryPayload(f)}')
assert 'ma1305Parse' not in fixture and fixture.count('ma1307LegacyParse')==4
(p/'src/ma1307_test.go').write_text(fixture)
