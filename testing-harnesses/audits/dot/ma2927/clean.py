from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
k='var ma2925FixClose atomic.Bool\n\n'
assert s.count(k)==1
s=s.replace(k,'',1)
a=s.index('	if ma2925FixClose.Load() {')
b=s.index('\n\ts.dumpReadCacheStats()',a)
x=s[a:b]
assert x.endswith('\n\t}')
body=x.split('\n',1)[1].rsplit('\n\t}',1)[0]
body='\n'.join(line[1:] for line in body.splitlines())
body=body.replace('\ts.auth.pubMu.Lock()','\ts.auth.pubMu.Lock()\n\tdefer s.auth.pubMu.Unlock()',1).replace('\n\ts.auth.pubMu.Unlock()','',1)
body=body.replace('\tgroups.mu.Lock()','\tgroups.mu.Lock()\n\tdefer groups.mu.Unlock()',1).replace('\n\tgroups.mu.Unlock()','',1)
s=s[:a]+'\ts.closeGroupedAuthority()'+s[b:]
k='// CreateBucket makes'
assert s.count(k)==1
s=s.replace(k,'''// closeGroupedAuthority tears down this Store's authority descriptors only.
// Match writer lock order and fence reloads before closing any read handle.
func (s *Store) closeGroupedAuthority() {
'''+body+'\n}\n\n'+k,1)
assert 'ma2925' not in s
Path(sys.argv[2]).write_text(s)
