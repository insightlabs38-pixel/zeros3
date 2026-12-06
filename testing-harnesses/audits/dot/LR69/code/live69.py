"""Observe real retained index arrays during a disposable native decode."""
from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
i=s.index("take := func(all []repCLSlot, allBlobs")
j=s.index("return c.err",i)
x=s[i:j]
if 'dirPhase++' in x:
    j=i+x.index("dirPhase++")
s=s[:j]+"if lr69Live != nil { lr69Live(c) }\n\t\t"+s[j:]
old="return repIXBuildClassIndex(handles, ids, k, true)"
assert s.count(old)==1
s=s.replace(old,'''if lr69Built != nil {
		x := repIXBuildClassIndex(handles, ids, k, true)
		lr69Built()
		return x
	}
	'''+old,1)
b.write_text(s)
