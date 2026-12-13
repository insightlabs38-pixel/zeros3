from pathlib import Path
import sys
src,dst=sys.argv[1:]
s=Path(src).read_text()
o='var ma2807Scratch=os.Getenv("MA2807_ROW")=="scratch"\n'
assert s.count(o)==1 and s.count("if ma2807Scratch && spans {")==1
s=s.replace(o,'').replace('if ma2807Scratch && spans {','if spans {')
assert "ma2807" not in s
Path(dst).write_text(s)
