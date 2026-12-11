from pathlib import Path
import sys
p, old, audited = map(Path,sys.argv[1:4])
t,b,c = (f.read_text() for f in (p,old,audited))
def block(s,start,end):
 i=s.index(start)
 return s[i:s.index(end,i)]
for start, finish, new_start in [
 ('func (g *nsGen) decodeHistory(', '// skipRef skips', '// A wire text is either'),
 ('func selectPruneVersions(', '// buildPruneFrames groups', 'func selectPruneVersions('),
]:
 original = block(b,start,finish)
 assert t.count(original)==1, start
 revised = block(c,new_start,finish) if new_start else ''
 t=t.replace(original,revised)
p.write_text(t)
