from pathlib import Path
import sys
src=Path(sys.argv[1]).read_text()
a,b=src.index("func (s *Store) carryLivePacksOnce("),src.index("\nfunc repackStore(")
w=src[a:b]
for c in ("len(req), maintWorkers()", "len(need), gateWorkers"):
    old="parallelForState("+c+", 32, func() *packHandles { return &packHandles{} },"
    assert w.count(old)==1
    new="parallelForState("+c+", 32, func() *packHandles { return &packHandles{scratch: dest == nil} },"
    w=w.replace(old,new,1)
Path(sys.argv[2]).write_text(src[:a]+w+src[b:])
