from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
marker='// Port source: zeros3-z3/parquetz3/meta.go\n// Column is one leaf column of the schema.'
assert s.count(marker)==1
s=s.replace(marker,Path('studies/5079/implementation.go.txt').read_text()+'\n'+marker)
Path(sys.argv[2]).write_text(s)
