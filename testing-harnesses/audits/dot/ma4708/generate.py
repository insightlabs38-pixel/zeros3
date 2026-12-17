import sys
from pathlib import Path
stock=Path(sys.argv[1]).read_text()
a=stock.index("func (s *Store) remoteOffload(opt ")
z=stock.index("\n// errOffloadShared",a)
candidate=stock[a:z]
for before,after in [
    ("s.computeReachabilityObserved(false,", "s.reachabilityScan(false,"),
    ("s.packUsages(rr.live())", "s.packUsagesLive(rr.liveSet())"),
]:
    if candidate.count(before)!=1: raise SystemExit("source drift "+before)
    candidate=candidate.replace(before,after)
Path(sys.argv[2]).write_text(stock[:a]+candidate+stock[z:])
