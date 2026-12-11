from pathlib import Path
p=Path(__file__).resolve().parent/'src'/'zeros3.go'
s=p.read_text()
a=s.index('func (s *Store) remoteOffload(')
b=s.index('// errOffloadShared',a)
t=s[a:b]
x='s.computeReachabilityObserved(false, func(scope'
y='s.packUsages(rr.live())'
assert t.count(x)==t.count(y)==1
t=t.replace(x,'s.reachabilityScan(false, func(scope').replace(y, 's.packUsagesLive(rr.liveSet())')
p.write_text(s[:a]+t+s[b:])
