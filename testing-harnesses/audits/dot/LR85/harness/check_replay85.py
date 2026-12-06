"""Reproducible edge controls for zero contention and a paced overload."""
from replay85 import WINDOWS,simulate,pct
r=[20]*128
for p in WINDOWS:
    end,w,out,checks=simulate(r,[],p)
    assert end==256 and not out and checks==0 and sum(w)==128
    assert len(w)==(8 if p=="fixed16" else 2)
jobs=[(t,30) for t in range(5,300,3)]
runs={p:simulate(r,jobs,p) for p in WINDOWS}
for end,w,out,checks in runs.values():
    assert [at for at,_ in out]==[at for at,_ in jobs]
    assert sum(w)==128
assert runs["unrestricted"][0]<runs["baseline64"][0]<runs["fixed16"][0]
def tail(p):
    return pct([lat for _,lat in runs[p][2]],.99)
assert tail("fixed16")<tail("pressure16")<tail("baseline64")
print("replay edge controls passed")
