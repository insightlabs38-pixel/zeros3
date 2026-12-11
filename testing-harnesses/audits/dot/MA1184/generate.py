from pathlib import Path
p=Path(__file__).resolve().parent
src=(p/'src/zeros3.go')
old=src.read_text()
a=old.index('func (s *Store) remoteOffload(')
b=old.index('\n}',a)+2
legacy=old[a:b]
s=(p.parent/'ma1183/src/zeros3.go').read_text()
a=s.index('func (s *Store) remoteOffload(');b=s.index('\n}',a)+2
f=s[a:b]
x='''var rr reachabilityResult
 if ma1183On.Load(){rr,err=s.reachabilityScan(false,observe)}else{rr,err=s.computeReachabilityObserved(false,observe)}'''
assert f.count(x)==1
f=f.replace(x,'rr,err:=s.reachabilityScan(false,observe)',1)
x='''var uses []packUsage
 if ma1183On.Load(){uses=s.packUsagesLive(rr.liveSet())}else{uses=s.packUsages(rr.live())}
 for _,u:=range uses{'''
assert f.count(x)==1
f=f.replace(x,'for _,u:=range s.packUsagesLive(rr.liveSet()){',1)
s=s[:a]+f+s[b:]
assert 'ma1183On' not in s
src.write_text(s)
t=p/'src/ma1184_test.go'
t.write_text(t.read_text()+'\n'+legacy.replace('func (s *Store) remoteOffload(','func (s *Store) ma1184LegacyOffload(',1)+'\n')
