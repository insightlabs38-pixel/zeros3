from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'ma1375/src/zeros3.go').read_text()
a=s.index('func (s *Store) ListObjectsV2(')
b=s.index('// =============================================================================',a)
old=s[a:b]
t=old
for x,y in (
 ('var lastGroup, last []byte','var lastGroup string'),
 ('bytes.Equal(cp, lastGroup)','string(cp) == lastGroup'),
 ('page.commonPrefixes = append(page.commonPrefixes, string(cp))','group := string(cp)\n page.commonPrefixes = append(page.commonPrefixes, group)'),
 ('lastGroup = append(lastGroup[:0], cp...)','lastGroup = group'),
 ('nsPrefixEnd(string(cp))','nsPrefixEnd(lastGroup)'),
 ('last = append(last[:0], cp...)','page.lastConsumedKey = group'),
 ('last = append(last[:0], key...)','page.lastConsumedKey = k'),
 ('page.lastConsumedKey = string(last)\n',''),
 ):
 assert t.count(x)==1,x
 t=t.replace(x,y,1)
(p/'src/zeros3.go').write_text(s[:a]+t+s[b:])
(p/'src/ma1378_baseline_test.go').write_text('package main\nimport "bytes"\n'+old.replace(' ListObjectsV2(', ' listMA1378Baseline(',1))
