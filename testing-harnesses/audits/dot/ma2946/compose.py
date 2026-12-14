from pathlib import Path
import re
import sys

base, fenced, bare, pack = [Path(p).read_text() for p in sys.argv[1:5]]

def block(s,a,b):
    k=s.index(a)
    l=s.index(b,k)
    return s[k:l]

def replace(s,a,b,new):
    old=block(s,a,b)
    assert s.count(old)==1
    return s.replace(old,new,1)

begin,end="type authReachCtx struct {","// verifyBodiesDeep"
reach=block(fenced,begin,end)
scratch=block(bare,"func (s *Store) newAuthReachScratch(","func (s *Store) newAuthReachCtx(")
assert "files:" not in scratch and "s.authFiles()" not in scratch
start="func (s *Store) newAuthReachCtx(res *reachabilityResult) *authReachCtx {\n"
beginning=reach.index(start)+len(start)
last=reach.index("\n",beginning)
assert reach[beginning:last].startswith("\ta := &authReachCtx{"),reach[beginning:last]
reach=reach[:beginning]+"\ta := s.newAuthReachScratch(res)"+reach[last:]
assert reach.count(start)==1
reach=reach.replace(start,scratch+start,1)
assert "a.fence" in reach and "a.files" in reach and "a.s.authMay()" in reach
base=replace(base,begin,end,reach)
a,b="func (s *Store) authAvailable(","type authVLoc struct"
availability=block(bare,a,b)
assert "newAuthReachScratch" in availability and "newAuthReachCtx" not in availability
base=replace(base,a,b,availability)
a,b="func (s *Store) carryLivePacksOnce(","\nfunc repackStore("
carry=block(base,a,b)
for shape in ("len(req), maintWorkers()","len(need), gateWorkers"):
    x="parallelForState("+shape+", 32, func() *packHandles { return &packHandles{} },"
    y="parallelForState("+shape+", 32, func() *packHandles { return &packHandles{scratch: dest == nil} },"
    assert carry.count(x)==1
    carry=carry.replace(x,y,1)
assert carry == block(pack,a,b)
base=replace(base,a,b,carry)
assert "agValidateSealedVictim(" in base
assert not re.search(r"\bma(?:2935|2938|2940|2941|2943)\w+\s+atomic\.",base)
Path(sys.argv[5]).write_text(base)
