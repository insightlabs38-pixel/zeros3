from pathlib import Path
import hashlib,re,sys
def native(f):
 out=[]
 text=Path(f).read_text()
 assert text.splitlines()[-1]=="PASS",f
 for l in text.splitlines():
  if "native\t" not in l:continue
  x=l.split("native\t",1)[1].split("\t")
  h=[bytes.fromhex(z) for z in x[-1].split(",")]
  assert len(h)==int(x[3])
  x[-1]=hashlib.sha256(b"".join(h)).hexdigest()
  out.append("\t".join(x))
 return sorted(out)
a,b=map(native,sys.argv[1:3])
assert len(a)==int(sys.argv[3]) and a==b,(len(a),len(b),list(set(a)-set(b))[:1])
print("fixture\tk0\tauto\tcomponents\tinput_sha256\tmeta_sha256\tordered_component_digests_sha256")
print("\n".join(a))
