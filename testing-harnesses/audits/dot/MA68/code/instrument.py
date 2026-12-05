from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func (s *Store) agTailLocked()')
z=s.index('// agLookup',a)
region=s[a:z];q=region
for old,new in (
 ('io.ReadAll(io.NewSectionReader(g.f, 0, fi.Size()))','ma68ReadTail(g.f, 0, fi.Size())'),
 ('io.ReadAll(io.NewSectionReader(g.f, base, fi.Size()-base))','ma68ReadTail(g.f, base, fi.Size()-base)')):
 q=q.replace(old,new)
assert q!=region
s=s[:a]+q+s[z:]
a='\t// A dropped tomb must not uncover its legacy file: unlink those first.'
assert s.count(a)==1
s=s.replace(a,'\tma68CompactProbe(frames)\n'+a)
p.write_text(s)
