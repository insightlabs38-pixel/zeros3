"""Conservative immutable file-level stripe lifetime economics.
Input is emitted by 976's fully verified native raw scratch pack fixture.
Never writes or changes any data pack. No physical EC or reclamation claim.
"""
import sys, collections, statistics
from dataclasses import dataclass
@dataclass(frozen=True)
class Pack:
    ix:int; born:int; last:int; logical:int; physical:int; records:int
def ceil(x, grain=4096):
    return ((x+grain-1)//grain)*grain
def stripe_price(rows, ordering, width=4, parity=2):
    epochs=collections.defaultdict(list)
    for r in rows: epochs[r.born].append(r)
    epoch_base=sum(r.physical*(r.last-r.born+1) for r in rows)
    stripe_count=tail=protected_epoch=parity_epoch=retained_data_epoch=initial_parity=0
    for born, ps in sorted(epochs.items()):
        if ordering=="size_known": ps.sort(key=lambda p:(-p.logical,p.ix))
        elif ordering=="hindsight_lifetime": ps.sort(key=lambda p:(p.last,p.ix))
        else: ps.sort(key=lambda p:p.ix)
        for at in range(0,len(ps),width):
            group=ps[at:at+width]; stripe_count+=1
            if len(group)<width: tail+=1
            end=max(p.last for p in group)
            life=end-born+1
            dat=sum(p.physical for p in group)
            par=parity*ceil(max(p.logical for p in group))
            initial_parity+=par
            retained_data_epoch+=dat*life; parity_epoch+=par*life
            protected_epoch+=(dat+par)*life
    return dict(stripes=stripe_count,tail=tail,data_epoch=epoch_base,protected_epoch=protected_epoch,
                retained_extra=retained_data_epoch-epoch_base,parity_epoch=parity_epoch,
                initial_parity=initial_parity,ratio=protected_epoch/max(1,epoch_base))
def main():
    cases=collections.defaultdict(list)
    for line in open(sys.argv[1]):
        name,mode,target,ix,born,last,logical,physical,n=line.split("\t")
        p=Pack(*map(int,(ix,born,last,logical,physical,n)))
        if p.last<p.born or p.logical<=0 or p.physical<p.logical: raise ValueError(p)
        cases[(name,mode,int(target))].append(p)
    assert len(cases)==24, (len(cases),list(cases))
    print("trace\tplacement\ttarget\twidth\tordering\tstripes\ttail\tdata_epoch\tprotected_epoch\tretained_extra\tparity_epoch\tinitial_parity\tprotected_ratio")
    for (name,mode,target),rows in sorted(cases.items()):
        assert len({p.ix for p in rows})==len(rows)
        for width in (4,8):
            for order in ("arrival","size_known","hindsight_lifetime"):
                r=stripe_price(rows,order,width=width)
                print(name,mode,target,width,order,r["stripes"],r["tail"],r["data_epoch"],r["protected_epoch"],r["retained_extra"],r["parity_epoch"],r["initial_parity"],f'{r["ratio"]:.4f}',sep="\t")
if __name__=="__main__":main()
