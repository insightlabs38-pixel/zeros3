from pathlib import Path
import re,sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
out='package main\n'
for n in ('syncLocalChunk','syncChunkDescriptor','syncPlan'):
    out+=re.search(r'(?m)^type '+n+r' struct \{\n.*?^\}',s,re.S|re.M)[0]+'\n'
out+=re.search(r'(?m)^func buildSyncPlan\(.*?^\}',s,re.S|re.M)[0]+'\n'
b.write_text(out)
