import sys
from pathlib import Path
a,b=map(Path,sys.argv[1:])
s=a.read_text()
lo=s.index('func zipParse(c *repCall)')
hi=s.index('// =============================================================================',s.index('func zipReadRange(',lo))
p=s[lo:hi]
def pc(x,y):
 global p
 assert p.count(x)==1,x
 p=p.replace(x,y,1)
pc('''func zipParse(c *repCall) ([]zipSeg, error) {
	if c.env.Cache != nil {''','''func zipParse(c *repCall) ([]zipSeg, error) {
	return zipParseRejectedBacking(c,nil)
}

func zipParseRejectedBacking(c *repCall, rejected *int) ([]zipSeg, error) {
	if rejected!=nil{*rejected=0}
	if c.env.Cache != nil {''')
pc('''	bad := func(what string) error { return repCorrupt("zip table %s", what) }''','''	backing:=cap(t)
	bad := func(what string) error { return repCorrupt("zip table %s", what) }''')
pc('''	if c.env.Cache != nil {
		c.env.Cache.putDerived(c.ID, segs, cost+int64(cap(segs))*120)
	}''','''	if c.env.Cache != nil {
		charge:=cost+int64(cap(segs))*120
		if rejected!=nil&&charge>c.env.Cache.max/4{*rejected=backing}
		c.env.Cache.putDerived(c.ID,segs,charge)
	}''')
pc('''func zipWrite(c *repCall, k int, s *zipSeg, plain io.ReaderAt, lo, hi int64, w io.Writer) error {
	switch s.kind''','''func zipWrite(c *repCall, k int, s *zipSeg, plain io.ReaderAt, lo, hi int64, w io.Writer) error {
	return zipWriteWithRejectedBacking(c,k,s,plain,lo,hi,w,0)
}
func zipWriteWithRejectedBacking(c *repCall, k int, s *zipSeg, plain io.ReaderAt,lo,hi int64,w io.Writer,rejected int) error {
	switch s.kind''')
pc('''z, err := zipSeekOf(c, k, s)''','''z, err := zipSeekRejectedBacking(c,k,s,rejected)''')
pc('''func zipSeekOf(c *repCall, k int, s *zipSeg) (*dfSeek, error) {
	var kb''','''func zipSeekOf(c *repCall,k int,s *zipSeg)(*dfSeek,error){
	return zipSeekRejectedBacking(c,k,s,0)
}
func zipSeekRejectedBacking(c *repCall, k int, s *zipSeg,rejected int) (*dfSeek, error) {
	var kb''')
pc('''	units := s.units
	z.unit = func''','''	units := s.units
	charge:=int64(len(s.skel))+224*int64(len(sk.Blocks))+80*int64(len(sk.Units))+4096
	if rejected>0&&c.env.Cache!=nil&&charge<=c.env.Cache.max/4 {
		units=zipDetachedSeekUnits(units,rejected)
	}
	z.unit = func''')
pc('''c.env.Cache.putDerived(key, z, int64(len(s.skel))+224*int64(len(sk.Blocks))+80*int64(len(sk.Units))+4096)''','''c.env.Cache.putDerived(key,z,charge)''')
pc('''// zipIndexBits decodes''','''// A rejected table would otherwise remain live through a small cached
// seeker's units. Bound added ownership without changing admission.
func zipDetachedSeekUnits(units [][]byte, backing int) [][]byte {
	const header=3*strconv.IntSize/8
	budget:=4096-len(units)*header
	if budget<=0 {return units}
	total:=0
	for _,u:=range units{
		if len(u)>budget-total{return units}
		total+=len(u)
	}
	if total==0||total>backing/4{return units}
	slab:=make([]byte,total)
	out:=make([][]byte,len(units))
	at:=0
	for i,u:=range units{
		copy(slab[at:],u)
		end:=at+len(u)
		out[i]=slab[at:end:end]
		at=end
	}
	return out
}

// zipIndexBits decodes''')
pc('''	segs, err := zipParse(c)
	if err != nil {''','''	var rejected int
	segs, err := zipParseRejectedBacking(c,&rejected)
	if err != nil {''')
pc('''return zipWrite(c, k, s, plain, max(off, s.out)-s.out, min(end, s.out+s.outLen)-s.out, w)''','''return zipWriteWithRejectedBacking(c,k,s,plain,max(off,s.out)-s.out,min(end,s.out+s.outLen)-s.out,w,rejected)''')
b.write_text(s[:lo]+p+s[hi:])
