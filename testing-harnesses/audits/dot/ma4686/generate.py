"""Build stock and lazy-label test twins of full native offload planning."""
import sys
from pathlib import Path
s=Path(sys.argv[1]).read_text()
start=s.index("func (s *Store) remoteOffload(opt ")
end=s.index("\n// errOffloadShared",start)
s=s[start:end]
a='groups := planRemoteObjects(cands, opt)'
b='root := fmt.Sprint(scope) + "\\x00" + bucket + "\\x00" + key'
c='if len(set) <= remoteCohortKeys {\n\t\t\t\tset[root] = struct{}{}'
for p in (a,b,c):
 if s.count(p)!=1:raise SystemExit("owner drift: "+p)
def variant(name, lazy):
 t=s.replace('remoteOffload(opt RemoteOffloadOptions)','remoteOffload'+name+'MA4686(opt RemoteOffloadOptions, note func([][]offloadMember))',1)
 t=t.replace(a,a+'\n\tif note!=nil { note(groups) }',1)
 if lazy:
  t=t.replace(b,'var root string',1).replace(c,'if len(set) <= remoteCohortKeys {\nif root=="" { '+b.replace(':=','=')+' };\n\t\t\t\tset[root] = struct{}{}',1)
 return t
Path(sys.argv[2]).write_text('package main\nimport("cmp";"context";"errors";"fmt";"os";"slices")\n'+variant("Stock",False)+variant("Lazy",True))
