from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text().replace("MA4230","MA4246").replace("ma4230","ma4246")
i=s.index("oldTrace :=")
j=s.index("\n",s.index("newTrace :=",i))
s=s[:i]+"arrowTrace:=ma4246Trace(t)"+s[j:]
old="ma4246Paired(t, l, f.File, raw, width, signed, oldTrace, newTrace)"
assert s.count(old)==1
b.write_text(s.replace(old,"ma4246Paired(t,l,f.File,raw,width,signed,arrowTrace[f.File])"))
