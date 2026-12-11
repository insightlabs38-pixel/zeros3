"""Compare completion accounting to per-flow transfer progress. No WAN benchmark."""
from collections import defaultdict
import math
import statistics

MIB=1<<20
STEP=.004
MIN_SAMPLE=1*MIB
WINDOW=.250

def trace(name):
    if name=="steady-mixed":
        return [
            ("large",.0,4.,64*MIB,2.),
            ("small",.0,4.,8*MIB,.125),
        ]
    if name=="downshift":
        return [
            ("large",.0,2.,64*MIB,2.),
            ("small",.0,4.,8*MIB,.125),
            ("large2",2.,4.,12*MIB,2.),
        ]
    if name=="tiny":
        return [
            ("part1",.0,4.,4*MIB,.008),
            ("part2",.0,4.,4*MIB,.008),
        ]
    if name=="staggered":
        return [
            ("large",.0,1.8,64*MIB,1.8),
            ("small",.0,4.,8*MIB,.125),
            ("medium",.75,3.,15*MIB,.5),
            ("tail",3.,4.,4*MIB,.03125),
        ]
    raise ValueError(name)

def events(flows):
    writes=[];leaves=[]
    for flow,t0,t1,rate,req in flows:
        last=t0
        j=0
        while last<t1-1e-9:
            end=min(t1,t0+(j+1)*req)
            time=last
            while time<end-1e-9:
                nxt=min(time+STEP,end)
                writes.append((nxt,flow,rate*(nxt-time),False))
                time=nxt
            writes.append((end,flow,0,True))
            leaves.append((last,end,rate))
            last=end
            j+=1
    writes.sort(key=lambda row:(round(row[0],10),row[3],row[1]))
    return writes,leaves

def credit(flows,stride):
    rows,leaves=events(flows)
    charge=defaultdict(float)
    history=[];next_t=0;bucket=0.;pulses=0;total=0.;sample=0.
    for at,flow,n,finished in rows:
        charge[flow]+=n
        if charge[flow]>0 and (finished or stride and charge[flow]>=stride):
            pulses+=1;bucket+=charge[flow];total+=charge[flow];charge[flow]=0.
        if at-next_t<WINDOW-1e-9 or bucket<MIN_SAMPLE:continue
        truth=sum(max(0,min(hi,at)-max(lo,next_t))*rate for lo,hi,rate in leaves)
        observed=bucket/(at-next_t)
        oracle=truth/(at-next_t)
        sample=observed if not sample else sample+.25*(observed-sample)
        history.append((at,observed,oracle,sample))
        next_t=at;bucket=0.
    assert abs(total-sum((b-a)*f for _,a,b,f,_ in flows))<1e-2
    return history,pulses,total

def main():
    print("trace stride_KiB updates calls sampler_med_abs_err p95_abs_err first_steady_ratio end_ewma_MiBs")
    for name in ("steady-mixed","downshift","tiny","staggered"):
        for stride in (0,64<<10,256<<10,1<<20,4<<20):
            h,p,n=credit(trace(name),stride)
            # Exclude windows straddling final shutdown only, not phase/rate shifts.
            err=sorted(abs(b/c-1)*100 for t,b,c,d in h if c>0)
            first=h[0][1]/h[0][2]
            print(name,stride//1024,len(h),p,round(statistics.median(err),2),
              round(err[(len(err)-1)*95//100],2),round(first,3),round(h[-1][3]/MIB,2))

if __name__=="__main__":
    main()
