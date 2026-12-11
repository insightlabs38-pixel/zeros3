from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'ma1411/src/zeros3.go').read_text()
a='func (s *Store) stageRecordsParallel('
i=s.index(a)
s=s[:i]+'''var ma1414Workers,ma1414Local atomic.Int64

'''+s[i:]
i=s.index(a)
j=s.index('// publishPack verifies',i)
t=s[i:j]
a='var h *packHandles'
assert t.count(a)==1
t=t.replace(a,'ma1414Workers.Add(1)\n'+a)
a='if tmpl.stageLocalReads {'
assert t.count(a)==1
t=t.replace(a,a+'\n ma1414Local.Add(1)')
s=s[:i]+t+s[j:]
(p/'src/zeros3.go').write_text(s)
