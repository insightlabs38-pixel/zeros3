from pathlib import Path
import sys
base, summary, legacy = [Path(p).read_text() for p in sys.argv[1:4]]
def block(s,a,b):
    i=s.index(a);j=s.index(b,i)
    return s[i:j]
def graft(s,a,b,chunk):
    old=block(s,a,b)
    assert s.count(old)==1
    return s.replace(old,chunk,1)
a,b="type authReachCtx struct {","// verifyBodiesDeep"
reach=block(summary,"type authReachDone struct {",b)
start="func (s *Store) newAuthReachCtx(res *reachabilityResult) *authReachCtx {\n"
i=reach.index(start)+len(start)
j=reach.index("\n",i)
line=reach[i:j]
assert line.startswith("\ta := &authReachCtx{") and "done:" in line and "files:" not in line
scratch="func (s *Store) newAuthReachScratch(res *reachabilityResult) *authReachCtx {\n"+line.replace("\ta :=","\treturn",1)+"\n}\n\n"
reach=reach[:i]+"\ta := s.newAuthReachScratch(res)"+reach[j:]
reach=reach.replace(start,scratch+start,1)
base=graft(base,a,b,reach)
for a,b,new_a in [
 ("func (s *Store) agAppendHooks(","// agWrite","func (s *Store) agAppendHooks("),
 ("func (s *Store) agDropLegacy(","// authRetireMany retires","func (s *Store) agDropLegacy("),
 ("func (s *Store) agRegroupLocked(","// agUngroup writes","func agReadLegacyRecord("),
]:
    base=graft(base,a,b,block(legacy,new_a,b))
assert base.count("func (s *Store) newAuthReachScratch(")==1
assert "a := s.newAuthReachScratch(&res)" in base
assert "agValidateSealedVictim(" in base and "scratch: dest == nil" in base
assert "ma2949Reuse" not in base and "ma2945Mode" not in base
Path(sys.argv[4]).write_text(base)
