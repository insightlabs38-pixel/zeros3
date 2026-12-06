from pathlib import Path
import hashlib,sys
base=Path(sys.argv[1]).read_text().splitlines()
o=set(base[1:])
def payload(path):
 text=Path(path).read_text(); assert text.splitlines()[-1]=="PASS",path
 r=set()
 for l in text.splitlines():
  if "native\t" not in l: continue
  fields=l.split("native\t",1)[1].split("\t")
  hashes=[bytes.fromhex(h) for h in fields[-1].split(",")]
  assert len(hashes)==int(fields[3])
  fields[-1]=hashlib.sha256(b"".join(hashes)).hexdigest()
  r.add("\t".join(fields))
 return r
a=payload(sys.argv[2]);b=payload(sys.argv[3])
assert len(o)==48 and len(a)==18 and a.isdisjoint(o) and b==o|a and len(b)==66
print(base[0]);print("\n".join(sorted(b)))
