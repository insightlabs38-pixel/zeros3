from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:]);s=a.read_text()
i=s.index('func (s *Store) runPrefix(');j=s.index('// holdPrefix',i)
v=s[i:j]
p='h := &packHandles{fds: &s.fds}'
assert v.count(p)==1
v=v.replace(p,'h := &packHandles{fds: &s.fds, scratch: ma3576PrefixScratch}')
s=s[:i]+'var ma3576PrefixScratch bool\n\n'+v+s[j:]
b.write_text(s)
