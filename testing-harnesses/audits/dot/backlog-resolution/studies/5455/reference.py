#!/usr/bin/env python3
"""Independent conservative two-way bounds with shared key groups.
Not PartBound reproduction; no optimizer or production query path changes.
"""
import argparse,bisect,collections,gzip,hashlib,json,math,statistics,time
def stable(k):
    return int.from_bytes(hashlib.sha256(json.dumps(k,sort_keys=True).encode()).digest()[:8],'big')
def partition(a,b,kind):
    ca=collections.Counter(k for k,_ in a);cb=collections.Counter(k for k,_ in b)
    keys=set(ca)|set(cb)
    if kind=='global': return lambda k:0,1,0
    if kind=='hash64':return lambda k:stable(k)%64,64,0
    heavy=sorted(keys,key=lambda k:(-(ca[k]*cb[k]),-max(ca[k],cb[k]),stable(k)))[:16]
    pos={k:i for i,k in enumerate(heavy)}
    if kind=='heavyhash':
        return lambda k:pos.get(k,16+stable(k)%48),64,len(json.dumps(list(pos.items()),separators=(',',':')).encode())
    # Group non-singleton keys of similar smoothed degree ratio. The ratio
    # assignment is learned from unfiltered *training* counts only, not queries.
    tail=sorted(keys-set(heavy),key=lambda k:((ca[k]+1)/(cb[k]+1),stable(k)))
    for i,k in enumerate(tail):pos[k]=16+min(47,i*48//max(1,len(tail)))
    return lambda k:pos.get(k,16+stable(k)%48),64,len(json.dumps(list(pos.items()),separators=(',',':')).encode())
def edges(b):
    vals=sorted(v for _,v in b)
    return sorted(set(vals[i*len(vals)//16] for i in range(1,16)))
def build(a,b,grp,n,ed):
    # Exact left totals/peaks and conservative right per-bin totals/peaks.
    ca=collections.Counter(k for k,_ in a)
    cb=collections.Counter((k,bisect.bisect_right(ed,v)) for k,v in b)
    A=[[0,0] for _ in range(n)]
    B=[[[0,0] for _ in range(len(ed)+1)] for _ in range(n)]
    for k,x in ca.items():
        g=grp(k);A[g][0]+=x;A[g][1]=max(A[g][1],x)
    for (k,i),x in cb.items():
        g=grp(k);B[g][i][0]+=x;B[g][i][1]=max(B[g][i][1],x)
    return A,B
def bound(s,ed,cut,ge):
    A,B=s
    # Retain the whole boundary bin when threshold intersects it; summing
    # per-bin peaks is an upper bound on any filtered per-key degree.
    if ge:
        keep=range(bisect.bisect_right(ed,cut),len(ed)+1)
    else:
        keep=range(bisect.bisect_right(ed,cut)+1)
    ans=0
    for a,b in zip(A,B):
        total=sum(b[i][0] for i in keep);peak=sum(b[i][1] for i in keep)
        ans+=min(a[0]*peak,a[1]*total)
    return ans
def exact(a,b,cut,ge):
    ca=collections.Counter(k for k,_ in a)
    cb=collections.Counter(k for k,v in b if (v>=cut if ge else v<=cut))
    return sum(x*cb[k] for k,x in ca.items())
def cohort(ev,offset):
    a=ev[offset:offset+4096];h=ev[offset+2048:offset+8192];c=ev[offset+1024:offset+7168]
    return (([(x['project'],x['v']) for x in a],[(x['project'],x['v']) for x in h]), ([(x['v'],x['t']) for x in a],[(x['v'],x['t']) for x in c]))
def main():
    p=argparse.ArgumentParser();p.add_argument('path');a=p.parse_args()
    with gzip.open(a.path,'rt') as f: ev=[json.loads(l) for l in f]
    assert len(ev)==21559
    train=cohort(ev,0)
    methods=('global','hash64','heavyhash','ratio64')
    specs={}
    for kind in methods:
        specs[kind]=[(partition(x,y,kind),edges(y)) for x,y in train]
    receipt=collections.defaultdict(list)
    for offset in (0,4096,8192,12288):
        data=cohort(ev,offset)
        vals=[sorted(v for _,v in b) for _,b in data]
        # Include severe tail and mean cardinality crossovers, independent cutoffs.
        queries=[(h,c) for h in (50,250,500,750,900,950,990,999) for c in (1,10,50,100,250,500,750,950)]
        cuts=[(vals[0][len(vals[0])*h//1000],vals[1][len(vals[1])*c//1000]) for h,c in queries]
        truth=[tuple(exact(*data[i],v,i==0) for i,v in enumerate(cut)) for idx,cut in enumerate(cuts)]
        for kind in methods:
            summaries=[];cost=0;build_start=time.perf_counter_ns()
            for (x,y),((grp,n,mapbytes),ed) in zip(data,specs[kind]):
                s=build(x,y,grp,n,ed);summaries.append((s,ed))
                cost+=mapbytes+n*16*(1+len(ed)+1)+8*len(ed)
            build_ns=time.perf_counter_ns()-build_start
            start=time.perf_counter_ns();observed=[];regret=[];ratios=[];ties=0
            for cut,t in zip(cuts,truth):
                bounds=tuple(bound(s,ed,cut[i],i==0) for i,(s,ed) in enumerate(summaries))
                assert all(b>=v for b,v in zip(bounds,t)),(offset,kind,cut,bounds,t)
                chosen=0 if bounds[0]<=bounds[1] else 1
                ties+=t[0]==t[1]
                observed.append(int(t[chosen]==min(t)))
                regret.append((1+t[chosen])/(1+min(t)))
                ratios.extend((1+b)/(1+v) for b,v in zip(bounds,t))
            query_ns=time.perf_counter_ns()-start
            rec=dict(offset=offset,kind=kind,arms=len(truth),right_order=sum(observed),ties=ties,median_bound_ratio=statistics.median(ratios),p95_bound_ratio=sorted(ratios)[int(.95*len(ratios))],max_bound_ratio=max(ratios),median_choice_regret=statistics.median(regret),max_choice_regret=max(regret),serialized_summary_model_bytes=cost,build_ns=build_ns,query_ns=query_ns)
            print(json.dumps(rec,sort_keys=True),flush=True);receipt[kind].append(rec)
    for kind,rs in receipt.items():
        print(json.dumps(dict(kind=kind,arms=sum(r['arms'] for r in rs),right_order=sum(r['right_order'] for r in rs),max_choice_regret=max(r['max_choice_regret'] for r in rs),max_bound_ratio=max(r['max_bound_ratio'] for r in rs)),sort_keys=True))
if __name__=='__main__':main()
