from pathlib import Path
import sys
a,b,c=map(Path,sys.argv[1:])
s=a.read_text()
def sub(x,y):
 global s
 assert s.count(x)==1,x
 s=s.replace(x,y)
sub("var ma3042SameHandle bool\n\n","")
x=s.count("ma3042ReadFrame(");assert x==2
s=s.replace("ma3042ReadFrame(", "readBoundedFileStat(")
i=s.index("\tvar fi os.FileInfo\n\tvar data []byte\n\tvar err error\n\tconst limit = maxSnapshotPayload")
j=s.index("\n\tif err != nil {",i)
s=s[:i]+"\tdata, fi, err := readBoundedFileStat(path, maxSnapshotPayload+snapshotHeaderSize+4)"+s[j:]
b.write_text(s)
t=c.read_text().replace("func TestMA3042SameOpenFile","func TestMA3049SameOpenFile").replace('ma3042ReadFrame(', 'readBoundedFileStat(')
i=t.index("func TestMA3042ReadCost(")
t=t[:i]
t=t.replace('ma3042SameHandle = true\n\tdefer func() { ma3042SameHandle = false }()\n\t','')
t=t.replace("TestMA3042Signed","TestMA3049Signed").replace("MA3042 exact","MA3049 exact")
t=t.replace('\n\t"fmt"','').replace('\n\t"time"','')
assert "ma3042" not in t
c.write_text(t)
