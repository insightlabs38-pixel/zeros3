from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
# Extend only the local test-only origin: a deliberately gated hedge can fail after its waiters joined.
p="\t} else if fail {\n\t\tw.WriteHeader(http.StatusInternalServerError)"
assert s.count(p)==1
s=s.replace(p,"\t\tif fail && a!=0 {w.WriteHeader(http.StatusInternalServerError);return}\n"+p,1)
b.write_text(s)
