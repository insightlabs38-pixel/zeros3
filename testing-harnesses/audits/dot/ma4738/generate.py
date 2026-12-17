"""Extract two narrow observation twins from pinned stock and guarded source."""
from pathlib import Path
import sys
stock, candidate = (Path(x).read_text() for x in sys.argv[1:3])
def replace(s,a,b):
    if s.count(a) != 1: raise ValueError(a)
    return s.replace(a,b,1)
def twin(s,name,variant):
    a=s.index("func (s *Store) remoteOffload(opt ")
    z=s.index("\n// errOffloadShared",a)
    t=replace(s[a:z],"remoteOffload(opt RemoteOffloadOptions)","offload"+name+"MA4738(opt RemoteOffloadOptions, observe func([][]offloadMember))")
    t=replace(t,"if !opt.Apply || len(groups) == 0 {","if observe != nil { observe(groups) }\n if !opt.Apply || len(groups) == 0 {")
    if variant=="binary":
        t=replace(t,"s.computeReachabilityObserved(false,","s.reachabilityScan(false,")
        t=replace(t,"s.packUsages(rr.live())","s.packUsagesLive(rr.liveSet())")
    return t
a=candidate.index("func offloadUseManifestLocator(")
z=candidate.index("func (s *Store) remoteOffload(",a)
out='package main\nimport("cmp";"context";"errors";"fmt";"os";"slices";"time")\n'
out+=candidate[a:z]+twin(stock,"Stock","stock")+twin(stock,"Binary","binary")+twin(candidate,"Guard","guard")
# This stock revision's imports are fully determined by the extracted text.
if "time." not in out: out=out.replace(';"time"','')
Path(sys.argv[3]).write_text(out)
