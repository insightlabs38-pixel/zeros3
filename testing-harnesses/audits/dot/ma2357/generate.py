from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func (s *Store) remoteOffload(')
z=s.index('groups := planRemoteObjects',a);q=s[a:z]
for old,new in [
 ('s.computeReachabilityObserved(false,','s.reachabilityScan(false,'),
 ('s.packUsages(rr.live())','s.packUsagesLive(rr.liveSet())'),
]:
 assert q.count(old)==1,(old,q.count(old))
 q=q.replace(old,new)
p.write_text(s[:a]+q+s[z:])
