from pathlib import Path
import hashlib,sys
baseline=Path(sys.argv[1]).read_text().splitlines()
target=set(baseline[1:])
f=Path(sys.argv[2]).read_text().splitlines()
assert f[-1]=="PASS"
present=set()
for l in f:
 if "native\t" not in l: continue
 x=l.split("native\t",1)[1].split("\t")
 hs=[bytes.fromhex(h) for h in x[-1].split(',')]
 assert int(x[3])==len(hs)
 x[-1]=hashlib.sha256(b"".join(hs)).hexdigest()
 present.add("\t".join(x))
assert len(present)==66 and present==target
print('66 exact native reconstruction/component receipts; sha256',hashlib.sha256(("\n".join(sorted(present))+"\n").encode()).hexdigest())
