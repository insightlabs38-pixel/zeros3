from pathlib import Path
import sys
a=Path(sys.argv[1]).read_text();b=Path('studies/5052/implementation.go.txt').read_text()
marker='// VisitRange visits at most limit positions in [lo,hi), in ascending order.'
assert a.count(marker)==1 and 'func (d *PuffinDeletionVector) CountRange(' not in a
Path(sys.argv[2]).write_text(a.replace(marker,b+'\n'+marker,1))
