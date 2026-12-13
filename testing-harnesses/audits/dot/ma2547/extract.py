from pathlib import Path
import re,sys
a,b=map(Path,sys.argv[1:])
src=a.read_text()
m=re.search(r'(?m)^type wholeMember struct \{\n.*?^\}',src,re.S|re.M)
b.write_text('package main\n'+m[0]+'\n')
