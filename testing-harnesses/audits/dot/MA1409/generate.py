from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'recovery-df7172/src/zeros3.go').read_text()
a='func (s *Store) publishPackExact('
i=s.index(a)
s=s[:i]+'''var ma1409RawProof atomic.Bool
var ma1409FastCalls,ma1409ProofNS atomic.Int64

'''+s[i:]
a='''	var info packInfo
	var err error
	if bodySHA != nil && !ingestAblate.fullVerify && allRawEntries(entries) {'''
assert s.count(a)==1
s=s.replace(a,'''    start:=time.Now()
'''+a+'''
        ma1409FastCalls.Add(1)
''')
a='return s.publishCheckedPack(t, staged, entries, info, nil)'
assert s.count(a)==1
s=s.replace(a,'ma1409ProofNS.Add(time.Since(start).Nanoseconds())\n '+a)
i=s.index('func (s *Store) carryLivePacksOnce(')
a='info, err = s.publishPack(sp.t, sp.path, sp.entries)'
assert s[i:].count(a)==1
s=s[:i]+s[i:].replace(a,'''if ma1409RawProof.Load()&&enc.isolate{
            info,err=s.publishPackExact(sp.t,sp.path,sp.entries,&sp.hash)
          }else{
            info,err=s.publishPack(sp.t,sp.path,sp.entries)
          }''',1)
(p/'src/zeros3.go').write_text(s)
