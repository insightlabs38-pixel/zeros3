import sys
from pathlib import Path
s=Path(sys.argv[1]).read_text()
a=s.index("func (s *Store) remoteOffload(opt ")
z=s.index("\n// errOffloadShared",a)
stock=s[a:z]
def variant(name):
 t=stock.replace("remoteOffload(opt RemoteOffloadOptions)","remoteOffload"+name+"MA4698(opt RemoteOffloadOptions, note func([][]offloadMember))",1)
 t=t.replace("groups := planRemoteObjects(cands, opt)","groups := planRemoteObjects(cands, opt)\n if note!=nil {note(groups)}",1)
 if name=="Binary":
  for before,after in (
    ("s.computeReachabilityObserved(false,", "s.reachabilityScan(false,"),
    ("s.packUsages(rr.live())", "s.packUsagesLive(rr.liveSet())")):
   if t.count(before)!=1:raise SystemExit(before)
   t=t.replace(before,after)
 return t
Path(sys.argv[2]).write_text('package main\nimport("cmp";"context";"errors";"fmt";"os";"slices")\n'+variant("Stock")+variant("Binary"))
