from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text();needle='// FileTreeExtent is a range of a file that has stored bytes; what lies between extents is a hole.';assert s.count(needle)==1;s=s.replace(needle,Path('studies/5283/native.inc').read_text()+'\n'+needle);Path(sys.argv[2]).write_text(s)
