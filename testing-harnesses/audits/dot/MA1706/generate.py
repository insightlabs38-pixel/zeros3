from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func (s *Store) compactLive(');b=s.index('\nfunc ',a+1)
q=s[a:b]
o='''			_, err := s.computeReachabilityObserved(false, obs)
			return err'''
n='''			if ma1706Binary {
				_,err:=s.reachabilityScan(false,obs)
				return err
			}
			_, err := s.computeReachabilityObserved(false, obs)
			return err'''
assert q.count(o)==1
s=s[:a]+'var ma1706Binary bool\n\n'+q.replace(o,n)+s[b:]
a=s.index('func (s *Store) tierStatus(');b=s.index('func printTierStatusHuman',a)
q=s[a:b]
o='scan, err := s.scanChunkFiles(rr.ReferencedChunks)'
assert q.count(o)==1
q=q.replace(o,'''var scan fileScanTotals
	var err error
	if ma1706Binary{
		// Tier status reports loose-file totals, not reachability classes.
		scan,err=walkFileBytes(filepath.Join(s.root,"chunks"),func(string)bool{return false})
	}else{
		scan,err=s.scanChunkFiles(rr.ReferencedChunks)
	}''')
o='usages := s.packUsages(rr.live())'
assert q.count(o)==1
q=q.replace(o,'''var usages []packUsage
	if ma1706Binary {usages=s.packUsagesLive(rr.liveSet())}
	else {usages=s.packUsages(rr.live())}'''.replace('\n\telse',' else'))
p.write_text(s[:a]+q+s[b:])
