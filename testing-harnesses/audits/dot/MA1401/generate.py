from pathlib import Path
p=Path(__file__).resolve().parent
q=p.parent
s=(q/'ma1396/src/zeros3.go').read_text()
i=s.index('func (s *Store) stageRecordsParallel(')
j=s.index('// publishPack verifies',i)
t=s[i:j]
a='b.addEncoded(c.sum, r.logical, r.payload, r.codec)'
assert t.count(a)==1
t=t.replace(a,a+'''
            // The writer consumes the record synchronously. Only queued
            // records need to retain their payload while the next window runs.
            w.recs[k].payload = nil''')
s=s[:i]+t+s[j:]
(p/'src/zeros3.go').write_text(s)
t=(q/'ma1396/src/ma1396_stage_ownership_test.go').read_text().replace('MA1396','MA1401')
(p/'src/ma1401_stage_ownership_test.go').write_text(t)
