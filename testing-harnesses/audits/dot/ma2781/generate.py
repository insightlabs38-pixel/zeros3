from pathlib import Path
import sys
base,diagnostic,out=[Path(x) for x in sys.argv[1:]]
s=base.read_text()
d=diagnostic.read_text()
a=s.index("func agReadSeal(")
b=s.index("// agScan lists",a)
aa=d.index("func agReadSeal(")
bb=d.index("// agScan lists",aa)
s=s[:a]+d[aa:bb]+s[b:]
a=s.index("func (s *Store) agVerify(")
b=s.index("\n}\n",a)+3
v=s[a:b]
old="""			if se, _, ok := agReadSeal(g.f, q, g.size); !ok || !slices.Equal(se, ents) {"""
assert v.count(old)==1
v=v.replace(old,"""			if _, _, ok := agReadSealCompare(g.f, q, g.size, &ents); !ok {""")
s=s[:a]+v+s[b:]
assert "ma2766VerifyMode" not in s
Path(out).write_text(s)
