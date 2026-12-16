from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
def x(old,new):
    global s
    assert s.count(old)==1,old
    s=s.replace(old,new)
x('if probe:=int(ma4178Probe.Load());probe>0&&complete>0&&complete<=384<<10{','if complete>0&&complete<=384<<10{')
x('m.sparse=make([]ma4178entry,slots);m.probe=probe','m.sparse=make([]ma4178entry,slots);m.probe=16')
x('ma4178Fallbacks.Add(1)','')
s=s.replace('ma4178entry','repZSshortHeadEntry').replace('ma4178Key','repZSshortHeadKey')
b.write_text(s)
