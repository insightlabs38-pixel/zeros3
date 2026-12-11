from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'recovery-df7172/src/zeros3.go').read_text()
a='func verifyPackFile('
i=s.index(a)
s=s[:i]+'''var ma1404Measure atomic.Bool
var ma1404MarkNS,ma1404StageNS,ma1404VerifyNS,ma1404VerifyCalls,ma1404StageDepth,ma1404VerifyDepth atomic.Int64

func ma1404Scope(depth,out *atomic.Int64)func(){
 if !ma1404Measure.Load(){return func(){}}
 first:=depth.Add(1)==1
 start:=time.Now()
 return func(){if first{out.Add(time.Since(start).Nanoseconds())};depth.Add(-1)}
}

'''+s[i:]
for name in ('verifyPackFile','verifyPackExact'):
 i=s.index('func '+name+'(')
 j=s.index('{',i)
 s=s[:j+1]+'''
 if ma1404Measure.Load(){ma1404VerifyCalls.Add(1)}
 defer ma1404Scope(&ma1404VerifyDepth,&ma1404VerifyNS)()
'''+s[j+1:]
a='func (s *Store) stagePackWithin(t tier, batch []compactCandidate, read func([32]byte) ([]byte, error), skip func(compactCandidate, error) error, comp *packCompressor, stageBytes int64, checkpoint func() error, bodyHash *[32]byte) (string, []packEntry, error) {'
assert s.count(a)==1
s=s.replace(a,a+'\n defer ma1404Scope(&ma1404StageDepth,&ma1404StageNS)()')
i=s.index('func repackStore(')
a='rr, err := store.reachabilityScan(false, nil)'
j=s.index(a,i)
s=s[:j]+'''ma1404Start:=time.Now()
 '''+s[j:j+len(a)]+'''
 if ma1404Measure.Load(){ma1404MarkNS.Add(time.Since(ma1404Start).Nanoseconds())}
'''+s[j+len(a):]
(p/'src/zeros3.go').write_text(s)
