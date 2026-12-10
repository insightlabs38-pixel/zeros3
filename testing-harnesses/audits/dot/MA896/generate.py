from pathlib import Path
s=Path("ma894/src/zeros3.go").read_text().replace("ma894","ma896")
assert s.count("var ma896Enabled atomic.Bool")==1
s=s.replace("var ma896Enabled atomic.Bool","var ma896Mode atomic.Int32",1)
old="if !ma896Enabled.Load() || c.env.Cache == nil {"
assert s.count(old)==1
s=s.replace(old,"mode:=ma896Mode.Load()\n if mode==0 || c.env.Cache==nil {",1)
old="if cost <= 2<<20 {"
i=s.index("func repSCparseSSTRangeRecipe(");j=s.index("var ma896Mode",i);a=s[i:j]
assert a.count(old)==1
a=a.replace(old,"if cost <= 2<<20 && (mode==1 || swap) {",1)
s=s[:i]+a+s[j:]
Path("ma896/src/zeros3.go").write_text(s)
