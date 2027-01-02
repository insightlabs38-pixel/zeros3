from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a='type bagMem struct {\n';assert s.count(a)==1;s=s.replace(a,a+' memoHits5426,memoMisses5426 int64\n')
if 'func (g *bagGroup) dictionaryKey(' in s:
 a='if e.key != nil {\n\t\t// The cache may be evicted by reserve.';b='if e.key != nil {\n g.m.memoHits5426++;memoHits5426.Add(1)\n\t\t// The cache may be evicted by reserve.'
 assert s.count(a)==1;s=s.replace(a,b)
 a='k := g.keyBytes(b, r)\n\th := g.m.hash(k, g.t.level)';b=a+'\n g.m.memoMisses5426++;memoMisses5426.Add(1)';assert s.count(a)==1;s=s.replace(a,b)
p.write_text(s)
