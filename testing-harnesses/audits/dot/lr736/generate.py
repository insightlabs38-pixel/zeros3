from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index('type wholeMember struct {')
b=s.index('// wholeOrder gives',a)
c=s.index('func planWhole(',b)
d=s.index('// wholePrefetch tells',c)
Path(sys.argv[2]).write_text('''package main
import ("cmp"; "container/heap"; "maps"; "math"; "slices")
type packLoc struct {pack int32; off uint64}
type digestTable struct {lens []int64}
func (t *digestTable) len() int {return len(t.lens)}
'''+s[a:b]+s[c:d])
