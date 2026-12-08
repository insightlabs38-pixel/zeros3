from pathlib import Path
from sys import argv
s=Path(argv[1]).read_text()
needle='func (r *remoteStore) prefetch(key string, size int64, ranges [][2]int64) {\n'
assert s.count(needle)==1
s=s.replace(needle,'var demandOnly657 bool\n\n'+needle+'\tif demandOnly657 { return }\n')
Path(argv[2]).write_text(s)
