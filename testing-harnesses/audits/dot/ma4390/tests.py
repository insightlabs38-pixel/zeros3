from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a='if ma4384OneShot.Load()-before != int64(len(positions)) {'
if a in s:
 i=s.index(a);j=s.index('\n\t}',i)+3;s=s[:i]+s[j:]
s=s.replace(' || ma4384OneShot.Load()!=b4','').replace('||ma4384OneShot.Load()!=b4','')
x='c, e := env.open(root.Rep)'
assert s.count(x)==1
s=s.replace(x,x+'\n\t\t\t\tif e==nil&&len(c.Rep.Members)<128{src.close();t.Fatal("large roster fixture collapsed")}')
assert 'ma4384OneShot' not in s
p.write_text(s)
