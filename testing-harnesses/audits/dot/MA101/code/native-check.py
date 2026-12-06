from pathlib import Path
import hashlib,sys
known=Path(sys.argv[1]).read_text().splitlines()
prior=set(known[1:])
for log in sys.argv[2:]:
 text=Path(log).read_text(); assert text.splitlines()[-1]=="PASS",log
 out=set()
 for l in text.splitlines():
  vals=l.split("native\t",1)
  if len(vals)!=2: continue
  parts=vals[1].split("\t")
  parts[-1]=hashlib.sha256(b"".join(bytes.fromhex(x) for x in parts[-1].split(','))).hexdigest()
  out.add("\t".join(parts))
 assert out==prior and len(out)==48, ((prior-out).pop() if prior-out else None, len(out), log)
 print(Path(log).name, len(out), hashlib.sha256(("\n".join(sorted(out))+"\n").encode()).hexdigest(), "identical to immutable MA100 baseline certificates")
