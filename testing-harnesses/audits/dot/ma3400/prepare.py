from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:]);s=a.read_text()
p='if end<=start||total<nsDebtFloor||suffix>=nsDebtFloor{t.Fatalf("default floor did not publish: total=%d bound=%d suffix=%d",total,sz,suffix)}'
assert s.count(p)==1
s=s.replace(p,'''if end!=start||total<nsDebtFloor||suffix!=total{
    t.Fatalf("control did not retain the same published bound: start=%d end=%d total=%d suffix=%d",start,end,total,suffix)
 }''')
s=s.replace('MA3392','MA3400')
b.write_text(s)
