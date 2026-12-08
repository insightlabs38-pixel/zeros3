from pathlib import Path
from sys import argv
s=Path(argv[1]).read_text()
a='var testPlanTouch692 bool'
assert s.count(a)==1
s=s.replace(a,a+'\nvar testPlanFinish693 func(bool,map[string]bool)')
a='\tc.st.Bytes, c.st.Files = c.total, len(c.old)-n\n}'
assert s.count(a)==1
s=s.replace(a,'\tc.st.Bytes, c.st.Files = c.total, len(c.old)-n\n if testPlanFinish693 != nil { testPlanFinish693(complete,c.used) }\n}')
Path(argv[2]).write_text(s)
