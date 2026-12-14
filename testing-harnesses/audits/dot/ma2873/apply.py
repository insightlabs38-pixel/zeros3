from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
assert s.count("ma2870Arm.Load()&1!=0")==3
assert s.count("var ma2870Arm atomic.Uint32")==1
Path(sys.argv[2]).write_text(s)
