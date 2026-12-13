from pathlib import Path
import sys
extent,diagnostic,out=(Path(x) for x in sys.argv[1:])
s=extent.read_text()
d=diagnostic.read_text()
a=s.index("func unmarshalAuthRecord(")
b=s.index("// ---- store-level state",a)
i=d.index("func unmarshalAuthRecord(")
j=d.index("// ---- store-level state",i)
s=s[:a]+d[i:j]+s[b:]
a=s.index("func (s *Store) agVerify(")
b=s.index("\n}\n",a)+3
v=s[a:b]
x="	var scratch []byte"
assert v.count(x)==1
v=v.replace(x,x+"\n\tvar decoded authRecord")
x="""			r, err := unmarshalAuthRecord(b[e.loc.off+9 : e.loc.off+e.loc.n-4])"""
assert v.count(x)==1
v=v.replace(x,"""			r, err := unmarshalAuthRecordReuse(b[e.loc.off+9:e.loc.off+e.loc.n-4], &decoded)""")
s=s[:a]+v+s[b:]
assert "ma2766VerifyMode" not in s
out.write_text(s)
