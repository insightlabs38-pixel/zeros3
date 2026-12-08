from pathlib import Path
from sys import argv
s=Path(argv[1]).read_text()
a='var testPlanFinish693 func(bool, map[string]bool)'
assert s.count(a)==1
s=s.replace(a,a+'\nvar testPlanPut694 func(string)')
a='\tc.use(c.path(kind, k))\n\tc.st.Written++'
assert s.count(a)==1
s=s.replace(a,'\tp:=c.path(kind,k)\n if testPlanPut694!=nil {testPlanPut694(p)}\n c.use(p)\n\tc.st.Written++')
Path(argv[2]).write_text(s)
