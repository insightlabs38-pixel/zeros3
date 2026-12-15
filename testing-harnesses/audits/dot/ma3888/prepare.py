from pathlib import Path
import sys
a,b,c=map(Path,sys.argv[1:])
s=a.read_text().replace("ma3808","ma3888").replace("MA3808","MA3888")
s=s.replace("var ma3806Mode int\n","").replace("\tdefer func() { ma3806Mode = 0 }()\n","")
x="for mode := range 4 {\n\t\t\t\t\tma3806Mode = mode"
assert s.count(x)==1
s=s.replace(x,"for _, mode := range []int{0} {")
assert "ma3806Mode" not in s
s=s.replace('"bytes"','"bytes"\n "context"')
b.write_text(s+'\n'+c.read_text().replace('MA3838','MA3888'))
