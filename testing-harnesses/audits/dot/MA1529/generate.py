from pathlib import Path
p=Path(__file__).resolve().parent/'src'/'zeros3.go'
s=p.read_text()
a=s.index('func (s *Store) remoteOffload(')
b=s.index('// errOffloadShared',a)
t=s[a:b]
x='\trr, err := s.computeReachabilityObserved(false, func(scope rootScope, bucket, key string, chunks []chunkRef) {'
assert t.count(x)==1
t=t.replace(x,'\tobserve := func(scope rootScope, bucket, key string, chunks []chunkRef) {')
x='''	})
	if err != nil {
		return rep, err
	}
	if !rr.OK()'''
assert t.count(x)==1
t=t.replace(x,'''	}
	var rr reachabilityResult
	if ma1529BinaryUsage {
		rr, err = s.reachabilityScan(false, observe)
	} else {
		rr, err = s.computeReachabilityObserved(false, observe)
	}
	if err != nil {
		return rep, err
	}
	if !rr.OK()''')
x='\tfor _, u := range s.packUsages(rr.live()) {'
assert t.count(x)==1
t=t.replace(x,'''	var usage []packUsage
	if ma1529BinaryUsage {
		usage = s.packUsagesLive(rr.liveSet())
	} else {
		usage = s.packUsages(rr.live())
	}
	for _, u := range usage {''')
x='\tif !opt.Apply || len(groups) == 0 {'
assert t.count(x)==1
t=t.replace(x,'\tif ma1529Plan != nil { ma1529Plan(groups, usage) }\n'+x)
p.write_text(s[:a]+'var ma1529BinaryUsage bool\nvar ma1529Plan func([][]offloadMember, []packUsage)\n\n'+t+s[b:])
