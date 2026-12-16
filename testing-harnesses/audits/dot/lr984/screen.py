"""Test bucket placement only, holding full Zstd hash keys fixed."""
from array import array
import gzip
import hashlib
import json
from pathlib import Path
import subprocess
import sys

root=Path(__file__).resolve().parent.parent
source=root/"lr621"/"corpus"/"zstd-1.5.7.tar.gz"
extra=root/"lr984"/"zstd-1.5.7.tar.gz"
info=dict(sha=hashlib.sha256(source.read_bytes()).hexdigest(),n=source.stat().st_size) if source.exists() else None
pin=root/"lr984"/"holdout.json"
if "--pin" in sys.argv:
    assert info is not None
    pin.write_text(json.dumps(info,indent=2)+"\n")
else:
    wanted=json.loads(pin.read_text())
    if info is None:
        if not extra.exists():
            subprocess.run(["curl","-fsSL","--max-time","24","--max-filesize",str(wanted["n"]),
                "https://github.com/facebook/zstd/releases/download/v1.5.7/zstd-1.5.7.tar.gz","-o",str(extra)],check=True)
        source=extra
        info=dict(sha=hashlib.sha256(source.read_bytes()).hexdigest(),n=source.stat().st_size)
    assert info==wanted
def placement(keys,kind):
    slots=1<<(2*len(keys)-1).bit_length()
    codes=array("I",[0])*slots
    vals=array("I",[0])*slots
    assert len(codes)==slots
    oldpos=0
    probes=[]
    oracle={}
    for pos,h in enumerate(keys,1):
        key=h if kind=="baseline" else h^(h>>11)
        j=(key*2654435761)&(slots-1)
        n=1
        while vals[j] and codes[j]!=h:
            j=(j+1)&(slots-1)
            n+=1
        prev=oracle.get(h,0)
        assert vals[j]==prev
        oldpos+=prev
        vals[j],codes[j],oracle[h]=pos,h,pos
        probes.append(n)
    return dict(extra=sum(probes)-len(probes),maximum=max(probes),past_first=sum(n>1 for n in probes),previous_position_sum=oldpos)

panels=[]
for path in sorted((root/"ma4144"/"fixture").glob("*.zst")):
    if path.stem.split("-")[-1] not in ("tiny","short","multi"):
        continue
    p=subprocess.run(["zstd","-q","-d","-c",str(path)],check=True,capture_output=True).stdout
    row=next(r for r in json.loads((root/"ma4144"/"fixture.json").read_text())["rows"] if r["file"]==path.name)
    assert len(p)==row["plain_bytes"] and hashlib.sha256(p).hexdigest()==row["plain_sha"]
    panels.append((path.stem,p))
with gzip.open(source,"rb") as f:
    hold=f.read(384<<10)
assert len(hold)==384<<10
for arm,n in (("tiny",4096),("short",96<<10),("multi",384<<10)):
    panels.append(("libzstd-"+arm,hold[:n]))
rows=[]
for name,p in panels:
    keys=[(((a|b<<8|c<<16|d<<24)*2654435761)&0xffffffff)>>10
          for a,b,c,d in zip(p,p[1:],p[2:],p[3:])]
    stock=placement(keys,"baseline")
    fold=placement(keys,"fold")
    assert stock["previous_position_sum"]==fold["previous_position_sum"]
    rows.append(dict(fixture=name,n=len(keys),baseline=stock,fold=fold))
assert len(rows)==9
print(json.dumps(rows,indent=2))
