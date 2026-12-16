from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text().replace("MA4230","MA4258")
assert s.count("[]int32{0, -8, -64, -80}")==1
s=s.replace("[]int32{0, -8, -64, -80}","[]int32{-64,-80,-96}")
start=s.index("newTrace :=");i=s.index("\n",start)
s=s[:i]+"\n arrowTrace:=ma4246Trace(t)"+s[i:]
needle='if expectExternal >= 0 && int64(external) != expectExternal {'
assert s.count(needle)==1
s=s.replace(needle,'''if width==-96 {wantParts=(footerLen-(64<<10)+(64<<10)-1)/(64<<10)+3;expectExternal=wantParts-1}
    '''+needle,1)
needle='ma4230Paired(t, l, f.File, raw, width, signed, oldTrace, newTrace)'
assert s.count(needle)==1
s=s.replace(needle,"ma4258Replay(t,l,f.File,raw,width,signed,oldTrace,newTrace,arrowTrace[f.File])")
b.write_text(s)
