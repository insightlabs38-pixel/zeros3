import sys
from pathlib import Path
a,b=map(Path,sys.argv[1:])
s=a.read_text()
lo=s.index("func zipParse(c *repCall)")
hi=s.index("// zipWrite writes",lo)
p=s[lo:hi]
def pc(a,b):
    global p
    assert p.count(a)==1,a
    p=p.replace(a,b,1)
pc('''	bad := func(what string) error { return repCorrupt("zip table %s", what) }''','''	ma3724Parses.Add(1)
	backing:=int64(cap(t))
	var headers int64
	hasBacking:=false
	bad := func(what string) error { return repCorrupt("zip table %s", what) }''')
pc('''			for range nu {
				l, ok := uv()''','''			if ma3724Mode==2 && nu>0 && nu<=int64(len(t)) {
				s.units=make([][]byte,0,int(nu))
			}
			for range nu {
				l, ok := uv()''')
pc('''		cost += int64(len(s.raw)+len(s.skel)) + 64''','''		cost += int64(len(s.raw)+len(s.skel)) + 64
		hasBacking=hasBacking || len(s.raw)>0 || len(s.skel)>0
		headers+=int64(cap(s.units))*ma3724UnitHeaderBytes''')
pc('''	if c.env.Cache != nil {
		c.env.Cache.putDerived(c.ID, segs, cost+int64(cap(segs))*120)
	}''','''	oldCharge:=cost+int64(cap(segs))*120
	charged:=oldCharge
	estimated:=64+headers+int64(cap(segs))*ma3724SegmentBytes
	if hasBacking {estimated+=backing}
	ma3724StockCharge.Store(oldCharge)
	ma3724BackingCharge.Store(estimated)
	if ma3724Mode!=0 {charged=estimated}
	if c.env.Cache != nil {
		c.env.Cache.putDerived(c.ID, segs, charged)
	}''')
b.write_text(s[:lo]+p+s[hi:])
