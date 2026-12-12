from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index("func decodeAuthRecord(");b=s.index("// ---- store-level state",a);q=s[a:b]
old="if np > 1 && np <= uint64(agTargetBytes)/33 {"
assert q.count(old)==1
q=q.replace(old,"if detail && np > 1 && np <= uint64(agTargetBytes)/33 {")
p.write_text(s[:a]+q+s[b:])
