"""Exact two-state lower envelopes from physical ext4 evidence."""
from collections import defaultdict
from fractions import Fraction
from pathlib import Path
import json,re,sys

pattern=r'MA45(?:04|16) physical width=(\d+) variant=(\S+) compression=true current=(\d+) retained=(\d+)'
def read(path):
    out=defaultdict(dict)
    for k,shape,n,r in re.findall(pattern,Path(path).read_text()):
        out[shape][int(k)]=(int(n),int(r))
    assert len(out)==3 and all(len(x)>=3 for x in out.values())
    return out
def envelope(values):
    cuts={Fraction(0),Fraction(1)}
    for c,r in values.values():
      for cc,rr in values.values():
        den=r-c-(rr-cc)
        if den:
          z=Fraction(cc-c,den)
          if 0<z<1:cuts.add(z)
    grid=sorted(cuts);out=[]
    for a,b in zip(grid,grid[1:]):
        m=(a+b)/2
        x=min(values,key=lambda k:(values[k][0]*(1-m)+values[k][1]*m,k))
        if out and out[-1][0]==x:out[-1]=(x,out[-1][1],b)
        else:out.append((x,a,b))
    return [{"chunk":x,"begin":float(a),"end":float(b),"begin_exact":str(a),"end_exact":str(b)} for x,a,b in out]
for name,p in zip(["synthetic128","ISOLET617"],sys.argv[1:]):
    for case,d in sorted(read(p).items()):
        print(json.dumps(dict(corpus=name,case=case,physical=d,envelope=envelope(d))))
