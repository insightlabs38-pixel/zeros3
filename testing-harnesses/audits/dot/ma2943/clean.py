from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a,b=s.index("var ma2932SkipNoLive"),s.index("// agRegroupLocked")
w=s[a:b]
w=w[w.index("func ma2936ValidSeal"):]
w=w.replace("ma2936ValidSeal","agValidateSealedVictim",1)
w=w.replace("if ma2936Fast.Load() && live == 0 {","if live == 0 {",1)
w=w.replace("ma2936ValidSeal(b, bytes)","agValidateSealedVictim(b, bytes)",1)
w=w.replace("\t\t\t\t\tma2932Skipped.Add(1)\n","",1).replace("\t\t\t\t\tma2936FastCount.Add(1)\n","",1)
p=w.index("\t\tif ma2932SkipNoLive.Load()")
q=w.index("\t\tfor _, e := range ents {",p)
w=w[:p]+w[q:]
assert "ma293" not in w
Path(sys.argv[2]).write_text(s[:a]+w+s[b:])
