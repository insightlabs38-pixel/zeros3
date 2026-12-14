from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index('func (s *Store) Close() error {')
b=s.index('// CreateBucket makes',a)
x=s[a:b]
k='\ts.repQueueStop(10 * time.Second)\n'
assert x.count(k)==1
x=x.replace(k,k+'''	if ma2925FixClose.Load() {
		s.auth.pubMu.Lock()
		groups:=&s.auth.ag
		groups.mu.Lock()
		groups.closed=true
		for _,g:=range groups.groups {g.f.Close()}
		groups.groups=nil
		groups.win=nil
		groups.wide=nil
		groups.older=nil
		groups.loaded=false
		groups.last=0
		groups.mu.Unlock()
		s.auth.pubMu.Unlock()
	}
''',1)
s=s[:a]+'var ma2925FixClose atomic.Bool\n\n'+x+s[b:]
a=s.index('type agLog struct {')
b=s.index('// agSlot is',a)
x=s[a:b]
k='\tloaded    bool'
assert x.count(k)==1
x=x.replace(k,k+'\n\tclosed    bool',1)
s=s[:a]+x+s[b:]
a=s.index('func (s *Store) agReloadLocked() error {')
b=s.index('// agTailLocked indexes',a)
x=s[a:b]
for k,v in {
 '\tx := &s.auth.ag\n\tx.reset()\n':'\tx := &s.auth.ag\n\tif x.closed {return errStoreClosed}\n\tx.reset()\n',
 '\tx.mu.RLock()\n\tstale':'\tx.mu.RLock()\n\tif x.closed {x.mu.RUnlock();return errStoreClosed}\n\tstale',
 '\tdefer x.mu.Unlock()\n\tif !x.loaded':'\tdefer x.mu.Unlock()\n\tif x.closed {return errStoreClosed}\n\tif !x.loaded',
}.items():
 assert x.count(k)==1,k
 x=x.replace(k,v,1)
s=s[:a]+x+s[b:]
a=s.index('func (s *Store) agLookup(')
b=s.index('// agLoadRecord resolves',a)
x=s[a:b]
for k,v in {
 '\tx.mu.RLock()\n\tloc, known = x.get(sha)':'\tx.mu.RLock()\n\tif x.closed {x.mu.RUnlock();return agLoc{},false,errStoreClosed}\n\tloc, known = x.get(sha)',
 '\tdefer x.mu.RUnlock()\n\tg := x.groups[loc.seq]':'\tdefer x.mu.RUnlock()\n\tif x.closed {return nil,errStoreClosed}\n\tg := x.groups[loc.seq]',
}.items():
 assert x.count(k)==1,k
 x=x.replace(k,v,1)
Path(sys.argv[2]).write_text(s[:a]+x+s[b:])
