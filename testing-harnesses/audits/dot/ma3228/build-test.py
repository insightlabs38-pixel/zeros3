from pathlib import Path
import sys
base,clean,prior,out=map(Path,sys.argv[1:])
def body(src):
    s=src.read_text()
    i=s.index("func (s *Store) authAvailable(")
    return s[i:s.index("type authVLoc struct",i)]
old=body(base).replace("func (s *Store) authAvailable(","func (s *Store) ma3228OriginalAvailable(",1)
fresh=body(clean)
instrumented=fresh.replace(
    "func (s *Store) authAvailable(man manifestV1)",
    "func (s *Store) ma3228CutAvailable(man manifestV1, read func([32]byte)(*authRecord,error), after func())",
    1)
assert instrumented.count("s.authLoad(sha)")==2
instrumented=instrumented.replace("s.authLoad(sha)","read(sha)").replace(
    "\troot, proofErr := read(sha)", "\tafter()\n\troot, proofErr := read(sha)")
tests=prior.read_text()
header=tests[:tests.index("func ma3215Fixture")]
tests=tests[tests.index("func ma3215Fixture"):]
tests=tests.replace("MA3215","MA3228").replace("ma3215","ma3228")
tests=tests.replace("\t\tdefer ma3213Direct.Store(false)\n","")
tests=tests.replace("\t\t\tma3213Direct.Store(false)\n\t\t\ta, x := l.s.authAvailable(m)\n\t\t\tma3213Direct.Store(true)","\t\t\ta, x := l.s.ma3228OriginalAvailable(m)")
assert tests.count("ma3213Direct.Store(arm == 1)")==1
tests=tests.replace("ma3213Direct.Store(arm == 1)\n\t\t\t\t\tma3213FastUses.Store(0)","call:=l.s.ma3228OriginalAvailable\n\t\t\t\t\tif arm==1{call=l.s.authAvailable}")
tests=tests.replace("ok, e := l.s.authAvailable(m)","ok, e := call(m)")
i=tests.index("\t\t\t\t\twant := int64(0)")
j=tests.index("\t\t\t\t\tt.Logf",i)
tests=tests[:i]+tests[j:]
assert "ma3213" not in tests
out.write_text(header+old+instrumented+tests)
