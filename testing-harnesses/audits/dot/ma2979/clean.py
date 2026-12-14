from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a="var ma2978FastPaths atomic.Bool\n\n"
b='ma2978FastPaths.Load() && (s.chunksDir == "" || s.chunksDir == root)'
assert s.count(a)==1 and s.count(b)==1
Path(sys.argv[2]).write_text(s.replace(a,"",1).replace(b,'s.chunksDir == "" || s.chunksDir == root',1))
