from pathlib import Path
from sys import argv
s=Path(argv[1]).read_text()
a='// put stores page idx of the object cached as name (best effort).'
assert s.count(a)==1
s=s.replace(a,'var recordDiskPage315 func(string, int64, int)\n\n'+a)
a='	c.stats.DiskWrites.Add(1)\n}'
assert s.count(a)==1
s=s.replace(a,'	c.stats.DiskWrites.Add(1)\n	if recordDiskPage315 != nil {\n		recordDiskPage315(name,idx,len(data))\n	}\n}')
Path(argv[2]).write_text(s)
a='func (r *remoteStore) prefetch(key string, size int64, ranges [][2]int64) {\n'
assert s.count(a)==1
s=s.replace(a,a+'	if os.Getenv("LR315_DEMAND_ONLY") == "1" {\n		return\n	}\n')
Path(argv[2]).write_text(s)
