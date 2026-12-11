from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func (store *Store) gcOffline(')
b=s.index('\nfunc ',a+1)
r=s[a:b]
for name in ('Chunk','Manifest'):
 old='unreachable{0}Paths = append(unreachable{0}Paths, path)'.format(name)
 assert r.count(old)==1
 r=r.replace(old,'if apply { '+old+' }')
s=s[:a]+r+s[b:]
p.write_text(s)
