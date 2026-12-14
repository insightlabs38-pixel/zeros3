from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:]);s=a.read_text()
a0=s.index("var ma3052Reuse bool")
b0=s.index("// xdFramePayload picks",a0) if False else s.index("func xdFramePayload(",a0)
r=s[a0:b0]
assert r.startswith("var ma3052Reuse bool\nvar ma3052Resets atomic.Int64\n\n")
r=r.replace("var ma3052Reuse bool\nvar ma3052Resets atomic.Int64\n\n","",1)
r=r.replace("func ma3052ResetDict(","func xdDeflateDictReuse(",1)
assert r.count("\t\tma3052Resets.Add(1)\n")==1
r=r.replace("\t\tma3052Resets.Add(1)\n","")
# Keep the xdFramePayload doc attached to the function, not the new helper.
d=s.rfind("// xdFramePayload picks",0,a0)
assert d>=0
docs=s[d:a0]
s=s[:d]+r+docs+s[b0:]
assert s.count("if ma3052Reuse && len(try) > 1 {")==1
s=s.replace("if ma3052Reuse && len(try) > 1 {","if len(try) > 1 {").replace("ma3052ResetDict(","xdDeflateDictReuse(")
assert "ma3052" not in s
b.write_text(s)
