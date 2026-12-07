"""Enumerate legal ordering of two illustrative chunkCacheShard.adapt calls."""
from itertools import combinations

# The late snapshot has more actual looks. Both calls already passed an
# outer admission/lookup threshold, and actual hits are monotone in time.
ACTUAL = ((4096, 32), (8192, 64))

def schedule(len1,len2):
    for a in combinations(range(len1+len2),len1):
        left=set(a)
        yield [0 if j in left else 1 for j in range(len1+len2)]

def run(order,method):
    shared=[0,0,0] # looks, hits, admissions at prior feedback window
    ps=[0,0]; receipts=[None,None]; won=[False,False]; owner=None; monotonic=True; timeline=[]
    for p in order:
        step=ps[p];ps[p]+=1
        if method in ("legacy","monotone-look-only","atomic-receipt"):
            if step==0:
                receipts[p]=ACTUAL[p]
            elif step==1:
                before=shared[0]
                new,admissions=receipts[p]
                won[p]=method=="legacy" or new>before
                if won[p]:
                    shared[0]=new
                    if method=="atomic-receipt": shared[1:]=[new,admissions]
                    if shared[0]<before:monotonic=False
            elif won[p] and method!="atomic-receipt":
                if step==2: shared[1]=receipts[p][0]
                else: shared[2]=receipts[p][1]
        else:
            if step==0:
                if owner is None: owner=p
            elif owner==p and step==1:
                # Worker acquisition precedes the metric reads. The live metrics
                # include the newer state if that request has begun before now.
                receipts[p]=ACTUAL[1 if ps[1]>0 else 0]
            elif owner==p and step==2:
                new,da=receipts[p]
                if new-shared[0]>=4096 or da-shared[2]>=32:
                    if new<shared[0]:monotonic=False
                    shared=[new,new,da]
            elif owner==p and step==3: owner=None
        timeline.append((p,step,tuple(shared)))
    return monotonic,len({shared[0],shared[1]})==1,tuple(shared),timeline

def main():
    for method in ("legacy","monotone-look-only","atomic-receipt","serialized"):
        total=rewind=mismatch=0; one=None
        for order in schedule(4,4):
            # Older measurement must occur before the newer count is present.
            if order[0]!=0: continue
            ok,aligned,_,trace=run(order,method)
            total+=1;rewind+=not ok;mismatch+=not aligned
            if not ok and one is None: one=trace
        print(method,total,"rewind",rewind,"final_split_receipts",mismatch)
        if one: print("one timeline",one)
if __name__=="__main__":main()
