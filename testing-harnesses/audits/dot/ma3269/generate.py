from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
k='if !reserveBudget(&r.hedging, 1, int64(max(1, remoteDemandSlots))) {'
assert s.count(k)==1
s=s.replace(k,k+'\n        if ma3269Denied!=nil{ma3269Denied(at,r.hedging.Load())}')
b.write_text(s+'\nvar ma3269Denied func(off int64, held int64)\n')
