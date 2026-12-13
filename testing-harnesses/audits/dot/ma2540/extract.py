from pathlib import Path
import re,sys
p,q=map(Path,sys.argv[1:])
s=p.read_text()
out='package main\nimport("encoding/hex";"fmt")\nconst maxSyncChunkBytes=256<<10\n'
for key in ('decodeHexSHA256','normalizedSyncDigest'):
    out+=re.search(r'(?m)^func '+key+r'\(.*?^\}',s,re.S|re.M)[0]+'\n'
q.write_text(out)
