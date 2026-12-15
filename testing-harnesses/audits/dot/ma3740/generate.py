import sys
from pathlib import Path
a,b=map(Path,sys.argv[1:])
s=a.read_text()
i=s.index("type zipSeg struct")
j=s.index("type zipEntry struct",i)
p=s[i:j]
x="\tindex           []byte // DF107: zipSegDeflateIdx seek index (nil: none)"
assert p.count(x)==1
p=p.replace(x,x+"\n\tma3740Backing int")
s=s[:i]+p+s[j:]
i=s.index("func zipParse(")
j=s.index("// zipIndexBits",i)
p=s[i:j]
def pc(x,y):
 global p
 assert p.count(x)==1,x
 p=p.replace(x,y,1)
pc('''	bad := func(what string) error { return repCorrupt("zip table %s", what) }''','''	backing:=cap(t)
	bad := func(what string) error { return repCorrupt("zip table %s", what) }''')
pc('''s := zipSeg{kind: t[0], out: out, plain: plain}''','''s := zipSeg{kind:t[0],out:out,plain:plain,ma3740Backing:backing}''')
pc('''	if c.env.Cache != nil {
		c.env.Cache.putDerived(c.ID, segs, cost+int64(cap(segs))*120)
	}''','''	oldQuote:=cost+int64(cap(segs))*120
	ma3740Quote.Store(oldQuote)
	if c.env.Cache != nil {
		c.env.Cache.putDerived(c.ID,segs,oldQuote)
	}''')
pc('''	units := s.units
	z.unit = func''','''	units := s.units
	seekCost:=int64(len(s.skel))+224*int64(len(sk.Blocks))+80*int64(len(sk.Units))+4096
	pin:=s.ma3740Backing
	if ma3740Detach && c.env.Cache!=nil && seekCost<=c.env.Cache.max/4 &&
		c.env.Cache.getDerived(c.ID)==nil {
		payload:=0
		for _,u:=range units{payload+=len(u)}
		if payload<=pin/4{
			chunk:=make([]byte,payload)
			small:=make([][]byte,len(units))
			at:=0
			for i,u:=range units{
				copy(chunk[at:],u)
				small[i]=chunk[at:at+len(u):at+len(u)]
				at+=len(u)
			}
			units,pin=small,payload
			ma3740Copies.Add(1)
		}
	}
	ma3740Retained.Store(int64(pin))
	z.unit = func''')
pc('''c.env.Cache.putDerived(key, z, int64(len(s.skel))+224*int64(len(sk.Blocks))+80*int64(len(sk.Units))+4096)''','''c.env.Cache.putDerived(key,z,seekCost)''')
b.write_text(s[:i]+p+s[j:])
