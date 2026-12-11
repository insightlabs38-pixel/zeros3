from pathlib import Path
p=Path(__file__).resolve().parent;s=(p/'src/zeros3.go').read_text()
a=s.index('func (s *Store) remoteOffload(')
b=s.index('\n}',a)+2
f=s[a:b]
x='rr, err := s.computeReachabilityObserved(false, func(scope rootScope, bucket, key string, chunks []chunkRef) {'
assert f.count(x)==1
f=f.replace(x,'observe:=func(scope rootScope,bucket,key string,chunks []chunkRef){',1)
x='\n\t})\n\tif err != nil {'
assert f.count(x)==1
f=f.replace(x,'''\n }
 var rr reachabilityResult
 if ma1183On.Load(){rr,err=s.reachabilityScan(false,observe)}else{rr,err=s.computeReachabilityObserved(false,observe)}
 if err!=nil{''',1)
x='for _, u := range s.packUsages(rr.live()) {'
assert f.count(x)==1
f=f.replace(x,'''var uses []packUsage
 if ma1183On.Load(){uses=s.packUsagesLive(rr.liveSet())}else{uses=s.packUsages(rr.live())}
 for _,u:=range uses{''',1)
s=s[:a]+f+s[b:]
(p/'src/zeros3.go').write_text(s)
