from pathlib import Path
import sys
p,t,q=map(Path,sys.argv[1:])
s=p.read_text()
a=s.index('func (s *Store) ListObjectsV2(')
z=s.index('// =============================================================================',a)
q.write_text(t.read_text()+'\n'+s[a:z].replace('func (s *Store) ListObjectsV2(', 'func (s *Store) ma4332StockList('))
