from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index("func buildObjectDiff(");b=s.index("// stringMapsEqual reports",a)
old=s[s.index("func ma3014StockDiff(",a):s.index("func ma3014FusedBuild(",a)]
q=s[s.index("func ma3014FusedBuild(",a):b]
q=q.replace("ma3014FusedBuild","buildObjectDiff",1)
m="ma3022SingleDigest.Load() && "
assert q.count(m)==1
q=q.replace(m,"",1)
m="\tif sameChunks && n >= 128 {"
assert q.count(m)==1
q=q.replace(m,"""	// Samples can reject this branch. The ordered prefix proof must
	// finish before a one-digest count is returned.
"""+m,1)
assert "ma3014" not in q and "ma3022" not in q
Path(sys.argv[2]).write_text(s[:a]+q+s[b:])
Path(sys.argv[3]).write_text("package main\n\n"+old.replace("ma3014StockDiff","ma3017ReferenceDiff"))
