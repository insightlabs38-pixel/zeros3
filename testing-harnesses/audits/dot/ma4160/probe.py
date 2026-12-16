from pathlib import Path
import re
import sys
a,b,out=map(Path,sys.argv[1:])
p=a.read_text().replace("4144","4160").replace("MA4160_ROOT","MA4144_ROOT")
p,n=re.subn(r"(?m)^([ \t]*)for k := range 5 \{\n[ \t]*arm := .*\n[ \t]*ma4140Mode = arm$",r"\1for _,arm:=range []int{3}{",p)
assert n==1
p=re.sub(r"(?m)^[ \t]*(var ma4140Mode int|defer func\(\) \{ ma4140Mode = 0 \}\(\)|ma4140Mode = 0)$","",p)
assert "ma4140Mode" not in p
p=p.replace("rounds := 3","rounds := 1")
s=b.read_text().replace("4140","4160")
s=s[s.index("func TestMA4160SSTFrameGeometry"):]
s,n=re.subn(r"(?m)^([ \t]*)for _, arm := range \[\]int\{0, 1, 2, 4, 7\} \{\n[ \t]*ma4160Mode = arm$",r"\1for _,arm:=range []int{3}{",s)
assert n==1
s=re.sub(r"(?m)^[ \t]*(defer func\(\) \{ ma4160Mode = 0 \}\(\)|ma4160Mode = 0)$","",s)
assert "ma4160Mode" not in s
x="if !bytes.Equal(out.Bytes(), encoded) {"
assert s.count(x)==1
s=s.replace(x,"if ring*4>32768||hist!=f.plain||head==0{t.Fatal(\"short-frame reserve not exercised\",ring,head,hist)}\n            "+x)
out.write_text(p+"\n"+s)
