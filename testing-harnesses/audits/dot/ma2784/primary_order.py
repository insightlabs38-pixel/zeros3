from pathlib import Path
import sys
p,q=(Path(a) for a in sys.argv[1:])
s=p.read_text()
a=s.index("func TestMA2783ReadPackBytes(")
s=s[:a]
s=s.replace('"bytes"\n','').replace('"errors"\n','').replace('"io/fs"\n','').replace('"math/rand"\n','').replace('"os"\n','').replace('"runtime"\n','').replace('"strconv"\n','').replace('"time"\n','')
x="want := cur.appendLocs(nil, k)"
assert s.count(x)==1
s=s.replace(x,x+"""
			best:=cur.best(&k)
			if (best==nil)!=(len(want)==0) || best!=nil && best.loc()!=want[0] {
				t.Fatal("primary locator disagrees with eager first",i,want,best)
			}
""")
s=s.replace("TestMA2783TierOrder","TestMA2784PrimaryTierOrder")
q.write_text(s)
