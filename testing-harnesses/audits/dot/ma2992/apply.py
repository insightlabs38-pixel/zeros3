from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
needle="""	if mode == 2 {
		schedule = false"""
assert s.count(needle)==1
s=s.replace(needle,"""	if mode == 2 || mode == 3 {
		ratio:=3
		if mode==3{ratio=5}
		schedule = false""",1)
needle="positive >= width/2 && 3*miss >= positive"
assert s.count(needle)==1
s=s.replace(needle,"positive >= width/2 && ratio*miss >= positive",1)
Path(sys.argv[2]).write_text(s)
