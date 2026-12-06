"""Change only the lab CLR tag and bounded native-body padding prediction."""
from pathlib import Path
import re,sys
i,o=map(Path,sys.argv[1:3])
s=i.read_text()
which=sys.argv[3] if len(sys.argv)>3 else "cc"
if which not in ("cc","tag-control"):raise ValueError(which)
old='const repCLrepMagic = "CLR1"'
assert s.count(old)==1 and '"CL71"' not in s
s=s.replace(old,'const repCLrepMagic = "CL71" // LR71 research-only, not a compatible stored representation')
def mod(name,a,b):
    global s
    start=re.search(r"^func "+name+r"\(",s,re.M).start()
    end=start+re.search(r"^}\n",s[start:],re.M).end()
    q=s[start:end];assert q.count(a)==1,(name,a)
    s=s[:start]+q.replace(a,b)+s[end:]
if which=="cc":
    mod("repCLbodyPredAt","if b[0] != 0 {","if b[0] != 0 && (b[0] != 0xcc || f.CLI.ManagedNativeRVA == 0) {")
    mod("repCLbodyPred","&& d[p] == 0","&& (d[p] == 0 || (d[p] == 0xcc && f.CLI.ManagedNativeRVA != 0))")
o.write_text(s)
