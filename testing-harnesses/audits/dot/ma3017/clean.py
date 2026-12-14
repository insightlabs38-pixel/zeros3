from pathlib import Path
import sys
src=Path(sys.argv[1]);out=Path(sys.argv[2]);stockout=Path(sys.argv[3]);adaptive=len(sys.argv)>4 and sys.argv[4]=='adaptive'
s=src.read_text()
a=s.index("func buildObjectDiff(")
b=s.index("// stringMapsEqual reports",a)
old=s[s.index("func ma3014StockDiff(",a):s.index("func ma3014FusedBuild(",a)]
q=s[s.index("func ma3014FusedBuild(",a):b]
q=q.replace("ma3014FusedBuild","buildObjectDiff",1)
if adaptive:
 i=q.index("\t\tdistinct := 0")
 j=q.index("\n\t\tuniqueA, uniqueB, shared",i)
 q=q[:i]+"\t\tdistinct := countDistinctDiffRows(a.Chunks)"+q[j:]
 q=q.replace("func ma3016CountDistinct(","func countDistinctDiffRows(",1)
assert all(x not in q for x in ("ma3014","ma3016"))
out.write_text(s[:a]+q+s[b:])
stockout.write_text("package main\n\n"+old.replace("ma3014StockDiff","ma3017ReferenceDiff"))
