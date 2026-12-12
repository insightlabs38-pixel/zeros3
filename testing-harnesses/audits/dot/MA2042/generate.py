from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a='func openRemoteDiskCache(dir string, limit int64, stats *remoteStats) *remoteDiskCache {'
assert s.count(a)==1
s=s.replace(a,'var ma2042Opened atomic.Int64\n\n'+a+'\n ma2042Opened.Add(1)',1)
p.write_text(s)
