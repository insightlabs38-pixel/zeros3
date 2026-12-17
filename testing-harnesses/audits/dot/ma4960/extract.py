from pathlib import Path
import hashlib
import sys
p,q=map(Path,sys.argv[1:])
raw=p.read_bytes()
assert hashlib.sha1(f'blob {len(raw)}\0'.encode()+raw).hexdigest()=="9ad1f5781e42094dc7573beacee8df0a469fac7a"
s=raw.decode()
def fn(k):
 a=s.index(k);b=s.index("\n}\n",a)+3;return s[a:b]
a=s.index("type tier uint8")
b=s.index("const (\n\ttierMarkerName",a)
tier=s[a:b]+fn("func (t tier) String()")+"\n"+fn("func tierRoot(")
a=s.index("func tierPackDir(")
b=s.index("\n",a)
tier+="\n"+s[a:b]+"\n"
space="\n".join(fn(f) for f in ("type spaceGate struct","func spaceFloorAuto(","func statfsSpace(","func (g *spaceGate) stat(","func (g *spaceGate) spare("))
stock=fn("func (s *Store) maintFitSpace(")
guard=stock.replace("maintFitSpace(sel []packUsage","maintFitSpaceDomain(dom [numTiers]tier, sel []packUsage",1)
assert guard.count('staged[u.tier]')==2
guard=guard.replace('staged[u.tier]','staged[dom[u.tier]]') # fixture uses supported tiers only.
q.write_text('package main\nimport ("sync";"sync/atomic";"syscall";"fmt";"path/filepath";"time")\n'+tier+'\n'+space+'\n'+stock+'\n'+guard+'\n')
