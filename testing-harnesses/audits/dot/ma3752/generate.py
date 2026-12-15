import sys,subprocess
from pathlib import Path
a,b=map(Path,sys.argv[1:])
root=Path(__file__).resolve().parents[1]
subprocess.run([sys.executable,str(root/'ma3722/generate.py'),str(a),str(b)],check=True)
s=b.read_text()
changes=[
('''	ticket:=uint64(0)
	id:=[32]byte{1}
	if ma3722On {
		c.rootTicket++
		ticket=c.rootTicket
		binary.LittleEndian.PutUint64(id[:8],ticket)
	}''','''	c.rootTicket++
	ticket:=c.rootTicket
	var id [32]byte
	binary.LittleEndian.PutUint64(id[:8],ticket)'''),
('if ma3722On {c.compactRootTickets()}','c.compactRootTickets()'),
('if ma3722On {c.order[0]=repCacheKey{}}','c.order[0]=repCacheKey{}'),
('(!ma3722On||e.ticket==binary.LittleEndian.Uint64(k.id[:8]))','e.ticket==binary.LittleEndian.Uint64(k.id[:8])'),
]
for x,y in changes:
 assert s.count(x)==(2 if 'compactRootTickets()' in x else 1),x
 s=s.replace(x,y)
assert 'ma3722' not in s
b.write_text(s)
