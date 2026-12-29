from pathlib import Path
import sys,difflib
p=Path(sys.argv[1]);src=p.read_text();new=src+'\n'+Path('studies/3687/proof.go.txt').read_text()
Path('studies/3687/native.patch').write_text(''.join(difflib.unified_diff(src.splitlines(keepends=True),new.splitlines(keepends=True),fromfile='a/zeros3.go',tofile='b/zeros3.go')))
