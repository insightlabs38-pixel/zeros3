"""Plan-order uncertainty: feed a frozen perturbed forecast while serving the actual tape."""
import collections as c,csv,random,statistics as s,sys
from pathlib import Path
from replay import read_tape,replay
def forecast_replay(tape,pred,seed,sz,w,budget,mode,brake=True,lag_limit=None):
    use=c.defaultdict(c.deque)
    for i,k in enumerate(pred,1):use[k].append(i)
    mem=c.OrderedDict(seed)
    used=sum(mem.values());p=0;spent=miss=B=scans=ev=0
    active=True;fallback=0
    def nxt(k):
        if not use[k] or mode=="future" and use[k][0]>p+128:return 0
        return max(use[k][0],p+1)
    for idx,k in enumerate(tape):
        if active:
            if use[k]:
                if lag_limit is not None and abs(use[k][0]-(p+1))>lag_limit:
                    active=False;fallback=idx+1
                else:
                    p+=1;use[k].popleft()
            elif brake:active=False;fallback=idx+1
            else:p+=1
        if k in mem:mem.move_to_end(k);continue
        n=sz[k];spent+=w[k];miss+=1;B+=n
        if n>budget:continue
        if active and not nxt(k):continue
        if active and mode=="future" and used+n>budget:
            sel=nxt(k);room=budget-used
            for old in mem:
                scans+=1
                if not nxt(old) or nxt(old)>=sel:room+=mem[old]
                if room>=n:break
            if room<n:continue
        while used+n>budget:
            pick=next(iter(mem))
            if active:
                later=-1
                for old in mem:
                    scans+=1
                    v=nxt(old)
                    if not v:pick=old;break
                    if mode=="future" and v>later:pick=old;later=v
            used-=mem.pop(pick);ev+=1
        mem[k]=n;used+=n
        assert used<=budget
    return spent,miss,B,scans,ev,fallback

def perturb(tape,seed,window,drop):
    r=random.Random(seed)
    pred=[]
    for j in range(0,len(tape),window):
        windowed=list(tape[j:j+window]);r.shuffle(windowed)
        pred.extend(k for k in windowed if r.random()*100>=drop)
    return pred

def calc(file):
    budget,seed,sz,tape,(actual,actualB)=read_tape(file)
    base=replay(tape,seed,sz,{k:1 for k in sz},budget,"lru")[1]
    for m in ("dead","future"):
        for w in (1,4,8,16,32):
            for d in (0,2,5,12):
                for brake in (True,False) if d else (True,):
                    x=[forecast_replay(tape,perturb(tape,41000+i,w,d),seed,sz,{k:1 for k in sz},budget,m,brake) for i in range(15)]
                    yield (Path(file).stem.removeprefix("index-"),m,w,d,int(brake),15,base,actual["B"],s.median(y[1] for y in x),max(y[1] for y in x),min(y[1] for y in x),s.median(y[3] for y in x),sum(y[5]>0 for y in x),max(y[5] for y in x))
if __name__=="__main__":
    out=csv.writer(sys.stdout,delimiter="\t",lineterminator="\n")
    out.writerow(("family","mode","shuffle_window","drop_percent","brake","pairs","seq_lru_builds","actual_async_builds","median_builds","worst_builds","best_builds","median_advice_scans","fallback_cases","latest_fallback"))
    for f in sys.argv[1:]:out.writerows(calc(f))
