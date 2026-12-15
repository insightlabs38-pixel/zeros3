from pathlib import Path
import sys
a,b,c=map(Path,sys.argv[1:])
s=a.read_text()
l=s.index('func (s *Store) reconEstimate(');h=s.index('// selectPacks adds',l)
p=c.read_text().replace('ma3892Estimate','reconEstimate').replace('ma3892Mode&2!=0&&len(ws)<=2048','len(ws)<=2048')
assert 'ma3892Mode' not in p
b.write_text(s[:l]+p+'\n'+s[h:])
