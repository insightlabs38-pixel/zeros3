from pathlib import Path
r=Path(__file__).resolve().parent
for ref in ("ma1566","ma1567"):
 p=r.parent/ref/"generate.py"
 exec(compile(p.read_text(),str(p),"exec"),{"__file__":str(r/"generate.py")})
s=(r/"src"/"ma1567_generated.go").read_text()
a=s.index("func ma1567Decode1(")
b=s.index("\nfunc ma1567Decode2(",a)
t=s[a:b].replace("ma1567Decode1(","ma1568Combined(",1).replace("d.direct(","d.ma1566Direct(")
(r/"src"/"ma1568_generated.go").write_text("package main\n"+t)
