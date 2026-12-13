from pathlib import Path
import sys
p,mode,dst=sys.argv[1:]
s=Path(p).read_text()
if mode=="owner":
    a=s.index("func TestMA2768BoundaryRepresentation(")
    b=s.index("func TestMA2768NativeLocatorProbes(")
    s=s[:a]+s[b:]
    a=s.index("\truns := 0")
    b=s.index("\tbatch :=",a)
    s=s[:a]+"\truns := 0\n"+s[b:]
s=s.replace("TestMA2768","TestMA2774").replace("MA2768 shape=","MA2774 shape=")
assert s.count('os.Getenv("MA2768_LAYOUT")')==1
s=s.replace('os.Getenv("MA2768_LAYOUT")','os.Getenv("MA2774_LABEL")')
Path(dst).write_text(s)
