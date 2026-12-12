from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
for a,b in [('type remoteStore struct {','type remoteStore struct {\n ma2049NoAhead bool'),('if remoteReadahead {','if remoteReadahead && !r.ma2049NoAhead {')]:
 assert s.count(a)==1
 s=s.replace(a,b,1)
p.write_text(s)
