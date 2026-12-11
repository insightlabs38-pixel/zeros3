from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func (s *Store) remoteOffload(');b=s.index('// errOffloadShared',a)
q=s[a:b]
o='rr, err := s.computeReachabilityObserved(false, func(scope rootScope, bucket, key string, chunks []chunkRef) {'
assert q.count(o)==1
q=q.replace(o,'observe := func(scope rootScope, bucket, key string, chunks []chunkRef) {')
o='''	})
	if err != nil {
		return rep, err
	}
	if !rr.OK()'''
n='''	}
	var rr reachabilityResult
	if ma1709Binary {rr,err=s.reachabilityScan(false,observe)} else {rr,err=s.computeReachabilityObserved(false,observe)}
	if err!=nil{return rep,err}
	if !rr.OK()'''
assert q.count(o)==1
q=q.replace(o,n)
o='for _, u := range s.packUsages(rr.live()) {'
n='''var usage []packUsage
	if ma1709Binary {usage=s.packUsagesLive(rr.liveSet())}else{usage=s.packUsages(rr.live())}
	for _,u:=range usage{'''
assert q.count(o)==1
s=s[:a]+'var ma1709Binary bool\n\n'+q.replace(o,n)+s[b:]
p.write_text(s)
