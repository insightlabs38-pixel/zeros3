from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
q='block := make([]byte, authImportBatchFrame)'
assert s.count(q)==1
b.write_text(s.replace(q,'block := make([]byte, int(min(decoded, authImportBatchFrame)))'))
