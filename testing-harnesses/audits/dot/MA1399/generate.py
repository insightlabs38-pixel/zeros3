from pathlib import Path
p=Path(__file__).resolve().parent
q=p.parent
s=(q/'ma1396/src/zeros3.go').read_text()
a='type stagedRecord struct {'
assert s.count(a)==1
s=s.replace(a,'''var ma1399DropConsumed atomic.Bool
var ma1399ConsumedPeak atomic.Int64

'''+a)
i=s.index('func (s *Store) stageRecordsParallel(')
j=s.index('// publishPack verifies',i)
section=s[i:j]
a='b.addEncoded(c.sum, r.logical, r.payload, r.codec)'
assert section.count(a)==1
section=section.replace(a,a+'''
            if ma1399DropConsumed.Load(){w.recs[k].payload=nil}
            if k+1==(3*len(w.recs)+3)/4 {
               var held int64
               for l:=range w.recs[:k+1]{held+=int64(cap(w.recs[l].payload))}
               for{
                 old:=ma1399ConsumedPeak.Load()
                 if old>=held||ma1399ConsumedPeak.CompareAndSwap(old,held){break}
               }
            }''')
s=s[:i]+section+s[j:]
(p/'src/zeros3.go').write_text(s)
t=(q/'ma1395/src/ma1395_stage_retention_test.go').read_text().replace('MA1395','MA1399').replace('StageRetention','StageConsumed')
t=t.replace('ma1395Drop','ma1399DropConsumed')
t=t.replace('ma1395ExtraHeld.Store(0)\n\t\t\t\t\tma1395Coded.Store(0)','ma1399ConsumedPeak.Store(0)')
a=t.index('held, coded := ma1395ExtraHeld.Load()')
b=t.index('\n\t\t\t\t}',a)
t=t[:a]+'''held:=ma1399ConsumedPeak.Load()
       if (held==0)!=(mode==1){t.Fatal("consumed retention expectation did not hold",mode,held)}
       t.Logf("MA1399 shape=%s mode=%d pair=%d consumed_at_three_quarters=%d ns=%d alloc=%d",shape,mode,pair,held,dt.Nanoseconds(),b.TotalAlloc-a.TotalAlloc)
'''+t[b:]
assert 'ma1395' not in t
(p/'src/ma1399_stage_consumed_test.go').write_text(t)
