from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index('type wholeMember struct');b=s.index('// wholeOrder gives',a)
c=s.index('// planWhole groups',b);d=s.index('// wholePrefetch tells',c)
out='''package main
import("cmp";"container/heap";"math";"maps";"slices")
type digestTable struct{ lens []int64 }
func(t *digestTable)len()int{return len(t.lens)}
type packLoc struct{pack int32;off uint64}
'''+s[a:b]+s[c:d]
Path(sys.argv[2]).write_text(out)
