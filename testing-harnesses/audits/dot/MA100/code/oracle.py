import re,sys
from pathlib import Path
s=Path(sys.argv[1]).read_text()
a=s.index("type repIXPrefixIndex struct")
z=s.index("// Zigzag maps",a)
x=s[a:z].rsplit("// Port source:",1)[0]
x=x.replace("repIXPrefixIndex", "ma100Prefix").replace("repIXNewPrefixIndex", "ma100NewPrefix")
def function(n):
 a=s.index("func "+n+"(")
 z=s.index("\n}",a)
 return s[a:z+2]
out='package main\nimport ("bytes";"cmp";"sort";"slices";"encoding/binary")\n'+x
for n in ('repIXSplitComp','repIXPackComp'):
 out+="\n"+function(n).replace(n,"ma100"+n)+"\n"
a=s.index("type repIXClassIndex struct")
z=s.index("// RefRec",a)
c=s[a:z].rsplit("// Port source:",1)[0]
for x,y in (("repIXClassIndex","ma100OldClass"),("repIXNewClassIndex","ma100NewOldClass"),("repIXPrefixIndex","ma100Prefix"),("repIXNewPrefixIndex","ma100NewPrefix")):
 c=c.replace(x,y)
out+=c
Path(sys.argv[2]).write_text(out)
